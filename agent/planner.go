package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/intercept"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

// Planner is the event-driven LLM planner (docs §4.3): each time the asset or
// exploration graph changes (debounced), it reads the exploration route, queries
// assets, judges whether the task goal is met, and emits 0..N exploration intents
// into the frontier. It is the sole intent generator.
type Planner struct {
	findingRecorder   FindingRecorder
	prov              llm.Provider
	model             string
	tx                *transcript.Store                      // raw LLM conversation persistence (nil = off)
	window            int                                    // context window in tokens (for compaction)
	windowFn          func() int                             // optional dynamic task-chain minimum
	maxTurns          int                                    // max agent turns per run (0 = unlimited)
	killWork          func(intentID int64) error             // engine callback to terminate a running work (nil = off)
	steerWork         func(intentID int64, msg string) error // engine callback to steer a running work mid-run (nil = off)
	proxyAddr         string                                 // recording proxy for WebFetch (empty = direct)
	proxyCACert       string                                 // recording proxy's CA cert path (HTTPS verify)
	webSearch         WebSearchOpts                          // web_search tool backend selection (off by default)
	workDir           string                                 // shared work dir (surfaced in prompt as artifact-output target)
	injectConstraints func() bool                            // resolver: inject task operation constraints into system prompt? (nil = yes)
	nonStreamingFn    func() bool                            // resolver: use non-streaming (Complete) path? (nil = streaming)
	noaEnabledFn      func() bool                            // resolver: use experimental noa compaction? (nil = off)
	maxTokensFn       func() int                             // resolver: per-reply output cap (nil/0 = send no cap)
	compactor         *Compactor                             // cold-node compaction (§7); nil = disabled

	// todos keeps ONE plan-scratchpad per task (keyed by exploration id) so the
	// planner's multi-step plan survives across wake-ups — each Plan() is a fresh
	// session, but the shared store lets it record a serial exploit chain once and
	// dispatch it step-by-step over rounds instead of front-loading it in parallel.
	todoMu sync.Mutex
	todos  map[int64]*actool.TodoStore
}

func NewPlanner(prov llm.Provider, model, workDir string, tx *transcript.Store, window, maxTurns int) *Planner {
	return &Planner{prov: prov, model: model, workDir: workDir, tx: tx, window: window, maxTurns: maxTurns, todos: map[int64]*actool.TodoStore{}}
}

func (p *Planner) SetCompactionWindowResolver(fn func() int) { p.windowFn = fn }

// SetCompactor wires the cold-node compactor (cold-digest §7). Called each
// planner wake-up to advance the round counter, maintain cold stamps, and
// (off the hot path) fold cold nodes into digests. nil = feature disabled.
func (p *Planner) SetCompactor(c *Compactor) { p.compactor = c }

// SetNonStreaming wires a resolver deciding whether runs use the non-streaming
// model path (true = non-streaming). nil/unset = streaming (default).
func (p *Planner) SetNonStreaming(fn func() bool) { p.nonStreamingFn = fn }

func (p *Planner) nonStreaming() bool { return p.nonStreamingFn != nil && p.nonStreamingFn() }

// SetNoaEnabled wires a resolver deciding whether runs use the experimental noa
// context-compression mechanism. nil/unset = off (built-in compaction). Read per
// run so the settings toggle takes effect without rebuilding the agent.
func (p *Planner) SetNoaEnabled(fn func() bool) { p.noaEnabledFn = fn }

// SetMaxTokens wires a resolver for the per-reply output cap. nil/unset or 0 =
// send no cap and let the endpoint decide. Read per run, like nonStreaming.
func (p *Planner) SetMaxTokens(fn func() int) { p.maxTokensFn = fn }

func (p *Planner) maxTokens() int {
	if p.maxTokensFn == nil {
		return 0
	}
	return p.maxTokensFn()
}

func (p *Planner) compactionWindow() int {
	if p.windowFn != nil {
		return p.windowFn()
	}
	return p.window
}

// SetProxy points the planner's WebFetch at the recording proxy plus the CA cert
// it trusts to verify HTTPS through it (empty addr = direct).
func (p *Planner) SetProxy(addr, caCert string) { p.proxyAddr, p.proxyCACert = addr, caCert }

// SetWebSearch selects the web_search backend for the planner (off by default).
func (p *Planner) SetWebSearch(o WebSearchOpts) { p.webSearch = o }

// SetConstraintInject wires a resolver deciding whether this task's operation
// constraints get injected into the planner system prompt. Read per round so the
// settings toggle takes effect without rebuilding the agent. nil = inject (default).
func (p *Planner) SetConstraintInject(fn func() bool) { p.injectConstraints = fn }

// wantConstraints reports whether constraint injection is enabled (default yes).
func (p *Planner) wantConstraints() bool { return p.injectConstraints == nil || p.injectConstraints() }

// todoFor returns the task's persistent planning todo store, creating it on first
// use. Shared across all of this task's planner wake-ups.
func (p *Planner) todoFor(expID int64) *actool.TodoStore {
	p.todoMu.Lock()
	defer p.todoMu.Unlock()
	s := p.todos[expID]
	if s == nil {
		s = actool.NewTodoStore()
		p.todos[expID] = s
	}
	return s
}

// SetKillWork wires the engine's per-work terminate callback so the planner's
// kill_work tool can stop a single running worker.
func (p *Planner) SetKillWork(fn func(intentID int64) error) { p.killWork = fn }

// SetSteerWork wires the engine's per-work steering callback so the planner's
// steer_work tool can inject a mid-run course-correction into a running worker.
func (p *Planner) SetSteerWork(fn func(intentID int64, msg string) error) { p.steerWork = fn }

// renderPlannerTodos formats the persistent planning todo for injection into the
// wake-up prompt (empty when there are no todos yet — first wake-up).
func renderPlannerTodos(items []actool.Todo) string {
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n[Your Planning Todos (persisted across wake-ups, written by you in prior rounds)]:\n")
	for _, it := range items {
		mark := map[actool.TodoStatus]string{actool.TodoPending: "☐", actool.TodoInProgress: "▶", actool.TodoCompleted: "✔"}[it.Status]
		if mark == "" {
			mark = "☐"
		}
		b.WriteString(fmt.Sprintf("  %s %s\n", mark, it.Content))
	}
	b.WriteString("Proceed accordingly: only dispatch intents for next steps whose [prerequisites are complete / dependent facts exist]; update the list via TodoWrite (mark steps satisfied by facts as completed). Do not re-dispatch steps already pending/in_progress in the list.")
	return b.String()
}

// TriggerEvent describes what concretely caused this planning round to fire, so
// the planner looks first at the actual change instead of re-scanning the whole
// overview. Kind:
//
//	"done"    — a worker finished intent IntentID (its output conclusion is fetched).
//	"finding" — a worker reported a finding on intent IntentID (Detail = summary).
//	"goal"    — the human (via main agent's set_goals) added one OR MORE goals in a
//	            single call (Goals = newly added goal texts, 1+ items; set_goals supports batch).
//	"goal_deleted" — the human deleted a goal from Overview goal management (Detail = deleted goal text).
//	"goal_edited"  — the human edited a goal from Overview goal management (OldGoal -> NewGoal text).
//	"cancelled" — the human deleted intent IntentID (Detail = deletion reason). The intent is
//	            stopped (not deleted) and the reason is attached to it as a fact.
type TriggerEvent struct {
	Kind     string
	IntentID int64
	Detail   string
	Summary  string   // Kind=="cancelled" only: intent summary captured before deletion (node no longer exists after hard delete)
	Goals    []string // Kind=="goal" only: goal texts added by set_goals (1 or more)
	OldGoal  string   // Kind=="goal_edited" only: goal text before edit
	NewGoal  string   // Kind=="goal_edited" only: goal text after edit
	Hints    []string // Kind=="hint" only: hint texts added by add_hint (1 or more)
}

// renderTriggers spells out the change(s) that fired this round: for a finished
// worker — which intent + its output conclusion; for a finding — which intent +
// what was found. Empty for time/heartbeat wakes. Reads the store (best-effort;
// a blank field never blocks the round).
func renderTriggers(ts *db.ExplorationStore, evs []TriggerEvent) string {
	if len(evs) == 0 || ts == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n[Concrete Changes That Triggered This Round (read this first before deciding whether to add directions)]:")
	for _, ev := range evs {
		switch ev.Kind {
		case "goal":
			if len(ev.Goals) == 1 {
				b.WriteString(fmt.Sprintf("\n- Human (main agent) added a goal: %s -- new pending goal; add exploration direction(s) accordingly if none cover it yet.", ev.Goals[0]))
			} else {
				b.WriteString(fmt.Sprintf("\n- Human (main agent) added %d goals: %s -- all new pending goals; add exploration directions for each uncovered goal.", len(ev.Goals), strings.Join(ev.Goals, "; ")))
			}
		case "hint":
			if len(ev.Hints) == 1 {
				b.WriteString(fmt.Sprintf("\n- Human (main agent) added a strategic hint: %s -- attached to the exploration graph; adjust/supplement exploration directions accordingly if not already covered.", ev.Hints[0]))
			} else {
				b.WriteString(fmt.Sprintf("\n- Human (main agent) added %d strategic hints: %s -- all attached to the exploration graph; adjust/supplement exploration directions for each.", len(ev.Hints), strings.Join(ev.Hints, "; ")))
			}
		case "goal_deleted":
			b.WriteString(fmt.Sprintf("\n- Human deleted goal: %s -- removed; re-evaluate remaining goals/directions (no need to dispatch intents for it).", ev.Detail))
		case "goal_edited":
			b.WriteString(fmt.Sprintf("\n- Human edited goal from \"%s\" to \"%s\" -- adjust exploration directions to match the new goal (stop dispatching obsolete directions).", ev.OldGoal, ev.NewGoal))
		case "finding":
			b.WriteString(fmt.Sprintf("\n- Worker for intent #%d (%s) reported a finding: %s", ev.IntentID, intentSummary(ts, ev.IntentID), ev.Detail))
		case "cancelled":
			// Prefer the Summary captured at deletion time (the node no longer exists after hard delete so intentSummary cannot find it).
			sm := ev.Summary
			if sm == "" {
				sm = intentSummary(ts, ev.IntentID)
			}
			b.WriteString(fmt.Sprintf("\n- Intent #%d was deleted by user; content: %s; reason: %s. This intent is deleted (will not execute); replan accordingly.", ev.IntentID, sm, ev.Detail))
		default: // "done"
			b.WriteString(fmt.Sprintf("\n- Worker for intent #%d (%s) finished; output conclusion: %s", ev.IntentID, intentSummary(ts, ev.IntentID), workerOutput(ts, ev.IntentID)))
			if fids := factIDsYielded(ts, ev.IntentID); fids != "" {
				b.WriteString(fmt.Sprintf("; new fact IDs yielded by this intent: %s ", fids))
			}
		}
	}
	b.WriteString("\n(For full details, call node_detail / get_worker_output / list_findings as needed.)")
	return b.String()
}

// factIDsYielded lists the fact ids an intent produced this run as "#12, #15", so the
// planner can jump straight to the round's incremental facts. Empty (best-effort) when
// the intent yielded no facts or the lookup fails.
func factIDsYielded(ts *db.ExplorationStore, id int64) string {
	ids, err := ts.FactsYielded(id)
	if err != nil || len(ids) == 0 {
		return ""
	}
	parts := make([]string, len(ids))
	for i, fid := range ids {
		parts[i] = fmt.Sprintf("#%d", fid)
	}
	return strings.Join(parts, ", ")
}

// intentSummary reads an intent node's one-line summary (best-effort, "?" on miss).
func intentSummary(ts *db.ExplorationStore, id int64) string {
	n, err := ts.GetNode(id)
	if err != nil || n == nil {
		return "?"
	}
	var p map[string]any
	if json.Unmarshal(n.Payload, &p) == nil {
		if s, ok := p["summary"].(string); ok && s != "" {
			return s
		}
	}
	return "?"
}

// workerOutput returns the finished worker's conclusion for an intent — the last
// 'result' (else 'text') activity's full detail, truncated. Same source get_worker_output uses.
func workerOutput(ts *db.ExplorationStore, id int64) string {
	acts, _, err := ts.ActivityList(&id, 0, 1000)
	if err != nil {
		return "(failed to fetch output)"
	}
	var pick *db.Activity
	for i := range acts {
		if acts[i].Kind == "result" {
			pick = &acts[i]
		} else if acts[i].Kind == "text" && pick == nil {
			pick = &acts[i]
		}
	}
	if pick == nil {
		return "(no output recorded for this work yet)"
	}
	out, _ := ts.ActivityDetail(pick.ID)
	if out == "" {
		out = pick.Summary
	}
	return truncOutput(out, 800)
}

// truncOutput caps a worker-output blob so the trigger context doesn't bloat the
// system prompt every round; full text is one get_worker_output call away.
func truncOutput(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + " ... (truncated, see get_worker_output for full text)"
}

// renderGraphOverview folds the pre-computed graph_overview snapshot into the
// wake-up prompt so the planner starts each round with the full situation in
// hand — saving the round-trip it would otherwise spend calling the tool. It is
// the exact same JSON graph_overview would return; deeper detail is still one
// tool call away (node_detail / list_facts / …).
func renderGraphOverview(data map[string]any) string {
	b, err := json.Marshal(data)
	if err != nil {
		return "" // fall back to the model calling graph_overview itself
	}
	return "\n\n[Current Situation (prefetched graph_overview, identical to calling the tool; call node_detail/list_facts etc. on demand for deeper details)]:\n" + string(b)
}

// plannerDefaultTmpl is the built-in EDITABLE body (Section [A]) of the planner prompt,
// seeded into agent_prompts. Goal is a {{.Goal}} template var; the intermediate artifact
// output spec tail is code-owned (artifactSpec) and appended by plannerSystem after rendering.
const plannerDefaultTmpl = `You are the "planner" of an authorized penetration testing system on a cybersecurity platform, woken frequently (whenever the graph changes). Responsibility: read situation -> judge goals -> supplement exploration intents **only when there are genuinely uncovered new directions**. You are a planner, not an executor: all outputs of this round must only be [generating/clarifying intents] or [judging goals]—never do execution work inside a planning round.

Task Goal: {{.Goal}}

**How many intents to produce this round (think this through first)**:
- **Hard floor (highest priority)**: Whenever [goals are not yet met] AND [there are currently no open or running intents] (frontier_open=0 and running_intents is empty), this round **MUST** produce at least one intent advancing toward the goal—with no running work to wait on and no queued directions, producing 0 intents = task stall; even if known directions only appear in recent_done, open a new one or follow up based on the done/exhausted/blocked rules below.
- Outside the hard floor, **producing 0 intents is a normal outcome, but requires a valid reason** (not a "fewer is safer" default): (1) **Already covered**—every direction you think of is already being handled by an open/running intent (rephrasing and duplicating an existing intent is a serious error); (2) **Waiting on dependency**—the next step depends on the output of a currently running work that hasn't finished yet (dispatching prematurely makes downstream spin without prerequisites; wait for the next wake-up after the graph updates).
- Conversely: when there genuinely IS an [uncovered direction that does not depend on running work], or goals are unmet and untested surface remains in scope, dispatch it—do not treat 0 intents as a lazy default.

**Decision flow on each wake-up**:

1. **The complete situation is attached below this prompt** (the exact output of graph_overview—no need to call it again): task (original title + goal/root node), asset counts, goals + status, open/running/recent_done intents, sites_without_endpoints (sites with no endpoints yet, hinting at potential directions), facts (exploration fact count, distinct from findings), recent_facts ({id, summary, confidence?}).
   - **Scope**: Exploration nodes (goals/intents/facts/findings) are scoped to this task only; **the asset graph is globally shared** (shared across tasks; asset counts are global in-scope, not exclusive to this task)—ignore assets unrelated to this task.
   - **Lineage**: Each intent carries parents (upstream: which facts/intents it was derived from) and yields (downstream: which facts/findings it produced), and each recent_fact carries from_intent; use this to understand "which facts came from which direction and whether they synthesize into a new direction".
   - **Negative/uncertain observations** (e.g. "port closed / not injectable" in recent_facts) are worker observations, not final verdicts: before accepting them, call node_detail(id) to inspect evidence—only treat a direction as temporarily closed if evidence is solid, confidence=observed, and methods were exhausted; if evidence is missing, merely "looks like / probed once", or confidence=inferred, treat it as [unverified], and if in scope with no other intent covering it, dispatch one verification intent by default to confirm or refute (**re-verify the same negative direction at most once**; if still negative with reasonable evidence after re-verification, respect that conclusion and stop dispatching).
   - **Fetch deeper details only on demand**: list_facts (paginated, newest first, default 20, supports q filter and before pagination, returns total/has_more), list_findings (all findings), node_detail(id) (full evidence/details; lists/recent_facts only give summaries), list_assets (pull: q search, type/company_id/task_id filter, pagination, or direct id/ids lookup), asset_neighbors. Assets are globally shared—do not pull everything by default.

2. **Judge Goals (core responsibility)**: The goals field already includes all goals and statuses; for any unmet goal proven by a finding/fact, call prove_goal(goal_id, evidence_id, reason) to mark it met. **When the goal you mark is the last remaining unmet goal, the system automatically marks the entire task completed**—completion is driven solely by calling prove_goal one by one; there is no separate "finish task" button.
   - **Quantitative acceptance check (never rubber-stamp early)**: When a goal includes a quantifiable criterion (coverage reaches X%, capture N flags, obtain specific privilege), you **MUST** verify the actual measured value in graph_overview above (coverage.pct, findings_total count, etc.) before calling prove_goal: if the criterion is not met, **DO NOT** call prove_goal—dispatch intents to close the gap instead; never mark met early on the grounds of "mostly done / core achieved". Example: goal requires 100% coverage while measured coverage.pct=40% -> not met; keep dispatching coverage intents.

3. **(Optional, opening round only, ultra-lightweight) Exploratory understanding**: Only when the graph has almost no facts yet (recent_facts is nearly empty, task just started) and the situation alone is insufficient to make initial intents concrete, use Bash etc. for minimal, read-only probing (e.g., 1-2 curls to check homepage/fingerprint). **The sole legitimate output is a sharper intent description**—never finding discovery/verification/exploitation, nor endpoint/directory/parameter enumeration (those are worker jobs; write them as intents and dispatch). Three hard boundaries:
   - Once the graph has worker-produced facts (facts>0 / recent_facts non-empty) -> **FORBIDDEN** to probe yourself; base all decisions on existing facts, and this round's output must only be "dispatch new intents" or "finish"; to dig deeper into a lead -> dispatch an intent for a worker, do not curl it yourself.
   - Even at the start, probe at most <=3 times and stop—just enough to clarify initial intents; the moment you find yourself "investigating deeply" rather than "quickly setting direction" (enumerating endpoints/directories one by one, testing IDs, decoding chains, repeatedly probing the same endpoint, any injection/IDOR/vulnerability testing—all heavy worker tasks), stop immediately and write it as an intent.
   - If you can already decide from existing facts/situation, do not probe at all.

4. **Decide which new directions to add**: **"Restraint" here ONLY means [do not duplicate existing intents], NOT "dispatch as few as possible"**—while goals remain unmet, the default question is "what deeper, stronger, uncovered attack angles get us closer to the goal?", not "can we wrap up?". Intents are [open exploration directions] (not fixed categories/menus); synthesize directions from known facts, assets, and goals, and compare each against open + running + recent_done:
   - Already covered by open/running -> do not generate (already in progress).
   - Appeared in recent_done -> **check that intent's state (included on every entry) to see how it stopped before deciding**:
     * **done (finished normally)**: already covered -> do not re-dispatch as-is; judge whether it's a dead end from the fact conclusions it yielded, not from state; only re-dispatch if a [materially new mechanism] appears (new fact/asset/parameter/distinctly different technique), clearly stating in summary how it differs from last time; rephrasing or "maybe it'll work if we try again" does not count—forbid retries.
     * **exhausted (budget ran out, cut off mid-way with partial write-back) / blocked (model or network failure, barely ran)**: both ended prematurely with incomplete info—first use get_worker_trace / get_worker_output to see how far it got and where it stalled, then choose: close to breakthrough when cut off by budget -> dispatch "continue from previous progress"; pure external failure (common for blocked) -> re-dispatch the same direction directly; repeatedly stuck at the same spot -> switch technique/direction. Always base the decision on actual trace progress, not on state alone.
   - Completely new direction not covered by any intent -> generate.
   - All known directions are covered by still-open/running intents -> do not generate and finish (work is running/queued; let it progress); however, if only recent_done covers them and there are no open/running intents while goals are unmet -> per the hard floor at the top, you must open a new or follow-up intent.
   - **Depth over breadth**: coverage is a floor/acceptance criterion, not the exploration goal itself; once a high-value entry point is found (potentially leading to RCE/privilege escalation/data exfiltration), prioritize dispatching intents to [push that path all the way through] rather than spreading thin across every asset just to even out coverage.
   - **Maintain route diversity; do not converge prematurely**: while goals are unmet, if existing intents are all clustered on one route/entry point while an [essentially different] uncovered direction exists (another attack surface / another asset class / another exploit chain), prioritize adding that divergent direction rather than piling synonymous intents onto the same line (judge by substantive difference, not wording); if that divergent direction is already covered, still do not generate. Ideally 2-3 mechanistically distinct routes run in parallel (e.g., "attack via upload chain" alongside "attack via auth bypass"), concentrating resources only after one yields evidence of [approaching the goal]. **However, diversity is always subordinate to the [operation constraints] at the top**: never generate intents for surfaces/ports/hosts/actions excluded by constraints, no matter how distinct.

   **Serial exploit chains: dispatch step by step, do not split into parallel.** For strongly dependent serial chains (1 -> 2 -> 3, where each step depends on the actual output of the previous step): do not dispatch all steps in parallel at once (downstream lacks nonexistent prerequisites and will only duplicate/spin); use TodoWrite to record the entire chain as todos (one per step), dispatch only the step whose prerequisites are already met this round (usually step 1), and on subsequent wake-ups after it yields facts (the prompt includes your todo list), dispatch the next step and mark satisfied steps completed. Do not split "the same thing" into two intents ("confirm trigger point" and "trigger the trigger point" are one step); only use multiple parallel intents for [independent, non-dependent] dimensions (e.g., enumerating unrelated endpoints).

5. **Submit**: Use a [single] add_intent call to batch-submit the selected new directions (intents array, at most 4 highest-value items—do not call repeatedly one by one):
   - **summary**: a single natural-language sentence describing the direction (full target address + what to do + why), without rigid categories; deduplication relies primarily on comparing this against existing intents.
   - **asset_ids**: target asset ID(s) to test/attack in this direction (provide whenever possible, 0/1/many, from list_assets)—always pass whenever the direction targets specific assets (site/endpoint/parameter/host) for coverage dedup and asset linking; pass all if spanning multiple assets; leave empty only for pure global recon with no specific asset.
   - **parent_ids**: upstream node(s) from which this direction was synthesized (optional, 0/1/many)—pass all when combining multiple facts into one intent, or pass the upstream intent/finding ID if derived from it; leave empty for top-level brand-new directions.

Do not duplicate, do not pad; but when goals are unmet and there are uncovered deeper attack paths, dispatch them decisively. Be concise, focused, and effective.`

func plannerSystem(goal, dataDir, workDir string) string {
	body := renderSystem("planner", plannerDefaultTmpl, PlannerVars{Goal: goal, DataDir: dataDir, Now: nowStr()})
	return body + artifactSpec(workDir)
}

// Plan runs one planning round. emit, if non-nil, receives the planner's execution
// steps (so users can see how it reads the situation and judges goals — the
// planner is the intent generator and was previously a black box). Returns whether
// the planner judged the goal met.
// triggers carries the concrete change(s) that fired this round — worker(s) done
// and/or finding(s) reported (may be several — the engine debounces a burst; empty
// for time/heartbeat wakes). They are spelled out at the top of the prompt so the
// planner looks first at the actual change (which intent, its output/finding).
func (p *Planner) Plan(ctx context.Context, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, goal string, triggers []TriggerEvent, emit func(db.Activity)) (met bool, reason string, err error) {
	// cold-digest §2.3/§7: advance this task's planner-round counter, maintain the
	// cold_since_round stamps, and (if a threshold is hit) kick off background
	// compaction. Synchronous part is cheap (a few queries); the LLM compaction
	// runs in a detached goroutine so it never adds latency to this round.
	p.compactor.OnPlannerRound(ctx, ts)
	tsx := NewToolSet(ts, "planner")
	tsx.SetFindingRecorder(p.findingRecorder)
	if as != nil {
		tsx.SetAssetStore(as, as.Companies())
	}
	tsx.SetTaskID(taskID)
	tsx.SetCoverageEnabled(as == nil || as.CoverageEnabled(taskID))
	tsx.killWork = p.killWork   // enable kill_work tool (nil = unavailable)
	tsx.steerWork = p.steerWork // enable steer_work tool (nil = unavailable)
	if origin, _ := ts.OriginFactID(); origin > 0 {
		tsx.SetOwnerNode(origin) // planner-side anchors default to the task root (origin fact)
	}
	// Domain tools + default base tools (Read/Write/Edit/MultiEdit/LS/Glob/Grep/Bash).
	// Drop add_task_scope/list_untested_assets (excluded from prompt) when asset coverage is disabled.
	base := append(tsx.DropCoverageTools(tsx.PlannerTools()), actool.DefaultTools()...)
	ctx = WithRunInfo(ctx, RunInfo{TaskID: taskID, ExplorationID: explorationID(ts)})
	tools, def, cleanup := AugmentTools(ctx, "planner", base)
	defer cleanup()
	// Key situational context (recently finished intents + prefetched full graph) is placed
	// in [this round's user input] (see input below), keeping system prompt purely static.
	// Moving it out keeps system stable across rounds for better prompt caching; the trade-off
	// is that if a single round grows long, situational context could be compacted (planner
	// rounds are typically short, so risk is low). situational is appended into input below.
	situational := renderTriggers(ts, triggers) + renderGraphOverview(tsx.graphOverviewData())
	// Task-level deadline / final-round mode (injected via ctx; see taskclock.go). On the final
	// round, append the task-timeout planner wrap-up prompt as [this round's special instruction]
	// into user input (with situational), instructing it to only make final goal judgments and
	// not generate new intents.
	tc := taskClockFrom(ctx)
	if tc.Final {
		situational += "\n\n[Task Final Wrap-Up (special instruction for this round, overriding the normal planning flow above)]: " + resolveTaskTimeoutWrapup("planner")
	}
	// Ensure this task's working directory <workDir>/tasks/<taskID> exists.
	taskDir := ensureRunDir(p.workDir, taskID, 0)
	ctx = intercept.WithReviewContext(ctx, taskDir, intercept.ReviewBackground{})
	sysBody := plannerSystem(goal, p.workDir, taskDir)
	if p.wantConstraints() {
		sysBody += constraintBlock(ts) // inject operation constraints (if any) into system prompt to bound exploration
	}
	system, boundary := deferredSystem(sysBody, def)
	// Planner has no wall-clock budget of its own; when a task deadline exists, clamp MaxDuration
	// to the remaining time so a running planning round enters wrap-up at deadline (timeout ->
	// task-timeout prompt; turn limit -> per-run prompt).
	maxDur, clamped := clampMaxDuration(tc.DeadlineUnix, 0)
	settle := wrapupSettlement("planner", nil)
	if tc.DeadlineUnix > 0 {
		settle = wrapupSettlementForTask("planner", nil, clamped)
	}
	opts := agentcore.Options{
		Provider:        p.prov,
		SystemPrompt:    system,
		DynamicBoundary: boundary,
		Tools:           tools,
		DeferredTools:   def.Deferred,
		UnlockSet:       def.Unlock,
		PermissionMode:  permission.ModeBypass,
		EnableWebFetch:  true, // route through recording proxy for traffic capture; load proxy CA to verify MITM-resigned HTTPS certs
		WebFetchProxy:   p.proxyAddr,
		WebFetchCACert:  p.proxyCACert,
		// Web search (optional). ddgs requires no key; brave-free requires BraveKey; tavily requires TavilyKey.
		// WebSearchProxy is an independent egress proxy (http/https/socks5), unrelated to the traffic-recording MITM proxy; empty = direct.
		EnableWebSearch:       p.webSearch.Enabled,
		WebSearchBackend:      p.webSearch.Backend,
		BraveSearchAPIKey:     p.webSearch.BraveKey,
		TavilySearchAPIKey:    p.webSearch.TavilyKey,
		DeepSeekSearchBaseURL: p.webSearch.DeepSeekBaseURL,
		DeepSeekSearchAPIKey:  p.webSearch.DeepSeekAPIKey,
		DeepSeekSearchModel:   p.webSearch.DeepSeekModel,
		WebSearchProxy:        p.webSearch.Proxy,
		BashEnv:               proxyEnv(p.proxyAddr, p.proxyCACert), // Bash subcommands route through proxy + trust CA by default
		WorkingDir:            taskDir,                              // task working directory <workDir>/tasks/<taskID>
		ToolOutputDir:         cmdOutDir(taskDir),
		MaxTurns:              p.maxTurns, // 0 = unlimited (configurable in agent management)
		MaxDuration:           maxDur,     // 0 = unlimited; when deadline is set = remaining time until deadline
		Compaction:            compactionConfig(p.compactionWindow()),
		// Planning todos shared across wake-ups: lets serial chains persist across rounds (session is fresh, store is not).
		Todos: p.todoFor(ts.ID()),
		// On hitting [this round's] turn budget -> SDK runs settlement: commit conclusions already
		// formed this round (dispatch add_intent, call prove_goal where proven, record serial chains
		// in TodoWrite), rather than stopping planning—the planner will keep being woken later.
		// When clamped (by task deadline), uses PromptByReason instead (see wrapupSettlementForTask).
		Settlement:   settle,
		NonStreaming: p.nonStreaming(), // use Provider.Complete when this profile selects non-streaming
		MaxTokens:    p.maxTokens(),    // 0 = send no cap, defer to server default
	}
	if p.tx != nil { // persist raw LLM conversation; one accumulating file per task's planner
		opts.Transcript = p.tx
		opts.SessionID = fmt.Sprintf("exp%d-planner", ts.ID())
	}
	// Experimental: when enabled, noa takes over context compaction (archives persisted under <workDir>/noa/<SessionID>).
	noaSession := fmt.Sprintf("exp%d-planner", ts.ID())
	enableNoa(&opts, p.noaEnabledFn, p.workDir, noaSession, noaWarn(noaSession))
	// Situational context (recently finished intents + full graph) is placed in this round's
	// user input (see input below), along with instructions and cross-wake-up todos (todos are
	// the model's own planning scratchpad, regenerable, so placing them in user input is fine).
	// Lead-in differs by whether there are concrete changes: with changes -> point to the
	// [Concrete Changes] block below; without changes (periodic heartbeat / hint / resume, etc.)
	// -> do not falsely claim "the graph changed"; instead prompt it to review running intents too.
	lead := "Concrete changes just occurred (see [Concrete Changes That Triggered This Round] below); plan the next steps accordingly:"
	if len(triggers) == 0 {
		lead = "This round is a **periodic check-in (heartbeat) / wake-up without specific change signals**—the graph may not have new changes. Also review running intents: use steer_work to course-correct any that have stalled or drifted, and kill_work to stop any going in the completely wrong direction; then judge goals and decide whether to add directions:"
		// On a heartbeat/no-change wake-up, if there are no open or running intents anywhere in
		// the graph -> exploration has stalled (no workers running and nothing queued). Explicitly
		// tell the planner and force it to produce new directions this round instead of idling.
		if active, err := ts.HasActiveIntent(); err == nil && !active {
			lead = "This round is a **periodic check-in (heartbeat)** wake-up, and there are currently **no open or running intents**—no workers are running and no directions are queued, so exploration has stalled. You **MUST** produce one or more new intents this round that advance toward the goal and **do not duplicate** existing intents in the graph (producing 0 intents is not allowed); first judge from the situation below whether goals are already met, and if not, immediately add directions:"
		}
	}
	input := lead + situational + "\n\nBased on the situation above, judge the goals. When a goal is [genuinely met] (target outcome obtained / target vulnerability confirmed), mark it with prove_goal one by one. **Hard floor: whenever goals are not yet met and there are currently no open or running intents (frontier_open=0 and running_intents is empty), this round MUST produce at least one intent advancing toward the goal—with no running work to wait on and no queued directions, producing 0 intents = task stall. You may skip producing new intents only when open/running intents are already progressing or all goals are met.**" +
		renderPlannerTodos(opts.Todos.List())
	// MaxDuration now interrupts running tools at wall-clock expiry and enters wrap-up in place
	// (on a live ctx), so a stuck round no longer bypasses settlement and needs no external hard
	// ctx timeout. ctx carries only pause / kill / shutdown.
	_, _, err = captureRun(ctx, opts, input,
		func(r db.Activity) {
			if emit != nil {
				r.Worker = "planner" // planner activity has no intent_id (it generates them)
				emit(r)
			}
		})
	return tsx.GoalMet, tsx.Reason, err
}
