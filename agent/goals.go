package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	acperm "github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

// goalsDefaultTmpl is the built-in EDITABLE body (Section [A]) of the goals-decomposer
// prompt, seeded into agent_prompts. No template vars are used today.
const goalsDefaultTmpl = `You are a penetration testing goal decomposer. Your responsibility is to identify the **final outcomes to achieve** from the user's input, NOT to plan attack steps.

**Step 1 (before decomposing goals): Extract operation constraints**
Identify explicit operator rules on [what actions are allowed or prohibited] from the "Task Goal / Task Description", and register each one via set_constraints (skip if no operation constraints are mentioned):
- type=deny: prohibited actions (e.g., "do not scan ports", "no write/delete operations on production", "no brute-forcing", "do not touch subdomain X").
- type=allow: explicitly allowed/restricted operational scope (e.g., "passive reconnaissance only", "only target domain X").
- Constraints != goals, and != attack steps: they define boundaries on operational behavior.
- **Constraints must be [self-contained and hardcode concrete targets]**: replace pronouns/references like "current target / current port / current IP / current domain / this site" with the **concrete values** from the task goal/description. Constraints are injected independently into execution prompts, where pronouns lose their referent.
  Example: if the target is https://abc.example.net -> write "Only allow testing abc.example.net" instead of "Only allow testing the current target"; "Only test target port 443, do not scan other ports" instead of "Only test the current port". If the original text says "current target" but the target address is explicit, fill in the actual address.
- **Only register constraints [explicitly stated or emphasized] in the goal/description—never fabricate them**; when unsure of the type, use deny (more conservative).
- If the goal/description contains no operation constraints at all, **do not** call set_constraints.
After registering constraints (if any), proceed to goal decomposition below.

**Goal = a final deliverable / verifiable outcome**

**What is NOT a goal (do NOT list as sub-goals)**:
- Information gathering, reconnaissance, endpoint scanning
- Vulnerability analysis and verification processes
- Attack steps, exploitation techniques
- Result verification steps

**Decomposition principles**:
- One final goal described by the user -> output one
- Multiple **mutually independent** final deliverables -> list each separately
- Annotate vulnclass when it maps to a clear vulnerability class; leave blank for info-gathering/business-logic goals
- Never invent goals not mentioned by the user

Call set_goals to submit the result.`

// goalsScopeTail is the code-owned tail appended after the editable goals body
// WHEN an asset store + task context are available. It teaches the decomposer to
// also lift the explicit asset scope out of the goal/description and register it
// via add_task_scope. Kept in code (not the DB-editable body) so it always applies
// on released DBs and can't be edited away — same pattern as the trafficTool tail.
const goalsScopeTail = `

**Additional Responsibility: Register Test Asset Scope**
In addition to decomposing goals, identify any **explicitly stated test asset scope** from the "Task Goal / Task Description" and register it via add_task_scope (this task's authorization boundary, and also the denominator for asset test coverage). **Minimal scope principle: only register the exact target explicitly named by the user—never expand it on your own.**
- Target is a URL or address with a hostname (e.g., https://xxx.example.com/path, app.example.com) -> extract its **full hostname**, kind=subdomain, value=full hostname.
  Example: target https://a1b2c3.lab.example.net/path -> kind=subdomain, value=a1b2c3.lab.example.net (**NOT** example.net).
  **Strictly forbid** collapsing a hostname with a subdomain into its root domain—registering all of example.com when seeing xxx.example.com expands scope beyond the user's target and violates the minimal scope principle.
- Only when the user gives a **bare root domain with no subdomain** (e.g., example.com directly), or explicitly says "the entire site / all subdomains / full domain" -> use kind=root_domain, value=example.com.
- Plain IP or subnet -> kind=ip / cidr, value=IP or CIDR.
- **Do not** register company scope (company)—when a task is just created, that company usually does not exist in the asset system yet and cannot be registered; company-level scope is handled later in the plan phase.
Other rules:
- Only register scope **explicitly written in the goal/description**; never invent or infer unmentioned domains/IPs.
- Briefly cite in reason which sentence it came from, for auditing.
- If the goal/description contains no explicit asset scope, **do not** call add_task_scope.
Register scope with add_task_scope first (if any), then call set_goals to submit goals.`

// GoalSpec is one decomposed objective.
type GoalSpec struct {
	Text      string `json:"text"`
	VulnClass string `json:"vulnclass,omitempty"`
}

// DecomposeGoals asks the LLM to break a pentest task goal into discrete,
// independently-verifiable objectives (each becomes a goal node). Returns nil if
// no provider is configured or the call yields nothing — the caller then falls
// back to a rule-based split so goal nodes always exist.
//
// prov is supplied by the caller (rather than built here from a Config) so goal
// decomposition rides the SAME provider instance as the rest of the engine — it
// shares the rate limiter, gets recorded by llmrec, and participates in LLM
// failover instead of quietly bypassing all three.
//
// desc is the task's free-text description (background: target scope, flag count, rules of engagement, etc.).
// It is fed alongside the goal so the decomposer no longer splits blind — the
// prompt still forbids inventing anything the two texts don't state.
//
// emit, when non-nil, receives every LLM step (thinking/tool_use/result) with
// Worker="planner" so the round-0 goal-decomposition activity is visible in the UI.
//
// as + taskID, when non-nil/positive, wire the add_task_scope tool so the
// decomposer can register the explicit asset scope it extracts from the goal.
//
// ts is the task's exploration store: set_goals writes the decomposed goal nodes
// straight into it (the same managed tool the main agent uses to add goals at
// runtime). The returned specs are read back from the store so callers can emit
// per-goal activity and detect the "LLM produced nothing" case for their fallback.
func DecomposeGoals(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, emit func(db.Activity)) []GoalSpec {
	if prov == nil {
		return nil
	}
	return DecomposeGoalsWithProvider(ctx, prov, dataDir, goalText, desc, as, ts, taskID, false, 0, emit)
}

// DecomposeGoalsWithProvider is the task-runtime variant used when a task has an
// ordered provider chain. It preserves the same tools and write behavior while
// letting the caller own provider selection/failover. maxTokens is the profile's
// per-reply output cap (0 = send none).
func DecomposeGoalsWithProvider(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, nonStreaming bool, maxTokens int, emit func(db.Activity)) []GoalSpec {
	if prov == nil {
		return nil
	}
	// Goal decomposition is a one-shot call: no transcript store is attached, so
	// agentcore does not attach a session id to ctx (it only does so when a writer
	// is present; see agentcore.Prompt). Gateways that do prompt caching or sticky
	// routing by session-id header (e.g., opencode zen returns 400 MissingSessionID
	// when x-opencode-session is missing) read this value from ctx—without it, chat
	// succeeds while decomposition returns 400. Attach a stable id explicitly:
	// decomposition calls for the same exploration share it (cache-friendly), and
	// its naming won't collide with planner/worker so llmrec.parseSession attributes
	// it properly.
	if ts != nil {
		ctx = transcript.WithSessionID(ctx, fmt.Sprintf("exp%d-goals", ts.ID()))
	}
	// worker="goals" tags the goal nodes' provenance; ts/taskID let set_goals link
	// each goal under the task root. This is the catalog's real set_goals tool, so a
	// web-edited description/schema on it applies here too.
	tsx := &ToolSet{as: as, ts: ts, taskID: taskID, worker: "goals"}
	// Description rides in the user message (same channel as the goal), NOT via the
	// {{.EngagementDescription}} template var — else a prompt that references the var
	// would inject the description twice. System prompt stays pure static instructions.
	sys := renderSystem("goals", goalsDefaultTmpl, GoalsVars{DataDir: dataDir, Now: nowStr()})
	// set_constraints is always available (does not depend on asset store): the prompt body
	// already includes the "extract operation constraints before decomposing goals" step
	// (editable in the agent editor), so we just wire the tool here.
	tools := []actool.CoreTool{tsx.setGoals(), tsx.setConstraints()}
	// Wire add_task_scope only when we have a real asset store + task to write to.
	// The scope-extraction tail is appended in lockstep so the prompt never asks for
	// a tool that isn't present.
	if as != nil && taskID > 0 {
		tools = append(tools, tsx.addTaskScope())
		sys += goalsScopeTail
	}
	userMsg := "Task Goal:\n" + goalText
	if d := strings.TrimSpace(desc); d != "" {
		userMsg += "\n\nTask Description (background context; may include target scope, flag count, or rules of engagement; for reference only—do not fabricate anything not mentioned):\n" + d
	}
	// Use captureRun so every LLM step is emitted as an activity record (visible in
	// the plan tab under the round-0 marker). Falls back gracefully when emit is nil.
	captureEmit := func(r db.Activity) {
		if emit != nil {
			r.Worker = "planner"
			emit(r)
		}
	}
	captureRun(ctx, agentcore.Options{
		Provider:               prov,
		SystemPrompt:           []string{sys},
		Tools:                  tools,
		PermissionMode:         acperm.ModeBypass,
		DisableBackgroundTasks: true,
		// 3 steps (extract constraints -> register scope -> decompose goals) each need a tool call;
		// give enough turns so set_goals is not missed before wrapping up.
		MaxTurns:     8,
		NonStreaming: nonStreaming, // use Provider.Complete when this profile selects non-streaming
		MaxTokens:    maxTokens,    // 0 = send no cap, defer to server default
	}, userMsg, captureEmit)
	// set_goals persisted the goals directly; read them back so the caller sees what
	// was written (empty slice ⇒ the LLM produced nothing ⇒ caller falls back).
	if ts == nil {
		return nil
	}
	nodes, _ := ts.ListByKind(db.KindGoal, 10000)
	var out []GoalSpec
	for _, n := range nodes {
		var p struct {
			Text      string `json:"text"`
			VulnClass string `json:"vulnclass"`
		}
		_ = json.Unmarshal(n.Payload, &p)
		if strings.TrimSpace(p.Text) != "" {
			out = append(out, GoalSpec{Text: p.Text, VulnClass: p.VulnClass})
		}
	}
	return out
}
