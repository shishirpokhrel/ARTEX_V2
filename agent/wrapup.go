package agent

import (
	"strings"

	"github.com/Autumn-27/norma/harness"
)

// Wrap-up / settlement prompt: when an agent is terminated due to turn budget
// exhaustion (MaxTurns) or timeout (run_seconds/MaxDuration), the SDK settlement
// phase injects this prompt so the agent can persist already-identified results
// and output a one-line summary instead of leaving the run incomplete.
//
// Each agent's wrap-up prompt can be overridden in the admin settings (stored in
// agents.wrapup_prompt); leaving it empty falls back to the built-in default here.
// Only the prompt body is editable; disabled tools and the wrap-up turn budget
// policy remain code-owned.

// WrapupOverride, if set, returns the stored wrap-up prompt for an agent key and
// whether a non-empty one exists. Wired by the server to the agents table (like
// PromptOverride for system prompts). nil / empty → the built-in default is used.
var WrapupOverride func(agentKey string) (string, bool)

// WrapupMaxTurnsOverride, if set, returns the admin-configured turn budget for the
// wrap-up phase of an agent and whether a positive one exists. Wired to the agents
// table. nil / ≤0 → the built-in per-agent default (wrapupTurnDefaults) is used.
var WrapupMaxTurnsOverride func(agentKey string) (int, bool)

// Built-in default wrap-up prompts indexed by agent key. worker reuses the
// historically hardcoded settleWrapUpPrompt (defined in worker.go); planner and
// mainagent each have their own; unrecognized keys (custom agents) fall back to
// the generic default.
var wrapupDefaults = map[string]string{
	"worker":    settleWrapUpPrompt,
	"planner":   plannerWrapUpDefault,
	"mainagent": mainAgentWrapUpDefault,
}

// wrapupTurnDefaults defines the built-in turn budget for each agent's own
// wrap-up phase (overridable via admin settings when >0). Each gets 10 turns so
// the settlement phase has enough steps to persist results. Unrecognized keys
// fall back to genericWrapupTurns.
var wrapupTurnDefaults = map[string]int{
	"worker":    10,
	"planner":   10,
	"mainagent": 10,
}

const genericWrapupTurns = 10

const plannerWrapUpDefault = "Your turn budget for this planning round is almost exhausted. Note that only THIS round is ending—the system will wake you again as the situation evolves, so the task is NOT terminating and you do not need to wrap up the entire plan here. Persist the conclusions you have already worked out so this round is not wasted, but do NOT force unnecessary intents just to wrap up (emitting 0 intents in this round is completely normal): (1) if you have already decided on exploration directions that should be dispatched now, submit them in a single add_intent batch (do not hold them back); (2) for any goal already proven met by a finding or fact, call prove_goal to mark it met (do not miss it); (3) if you identified a multi-step serial exploit chain, record it with TodoWrite so you can continue dispatching on the next wakeup. Finish the round directly after these actions without outputting summary text."

const mainAgentWrapUpDefault = "Your turn budget is almost exhausted and this interaction is about to end. Do not start any new exploration or actions. Output **a single plain-text sentence** summarizing current progress, key conclusions, and recommended next steps for the user."

const genericWrapUpDefault = "You are about to be terminated because your budget is exhausted. First write back any completed results that have not yet been persisted, then output **a single plain-text sentence** summarizing what you did and the key conclusions obtained (this sentence will be displayed as the result of this run)."

// WrapupDefault returns the built-in default wrap-up prompt for an agent key —
// used by the admin UI as the "restore default" value and empty-field placeholder.
func WrapupDefault(agentKey string) string {
	if d, ok := wrapupDefaults[agentKey]; ok {
		return d
	}
	return genericWrapUpDefault
}

// WrapupTurnsDefault returns the built-in wrap-up turn budget for an agent key —
// used by the admin UI as the "0 = default N" hint.
func WrapupTurnsDefault(agentKey string) int {
	if n, ok := wrapupTurnDefaults[agentKey]; ok {
		return n
	}
	return genericWrapupTurns
}

// resolveWrapup returns the effective wrap-up prompt: the DB override (if set and
// non-empty) over the built-in default.
func resolveWrapup(agentKey string) string {
	if WrapupOverride != nil {
		if t, ok := WrapupOverride(agentKey); ok && strings.TrimSpace(t) != "" {
			return t
		}
	}
	return WrapupDefault(agentKey)
}

// resolveWrapupTurns returns the effective wrap-up turn budget: a positive DB
// override over the built-in per-agent default.
func resolveWrapupTurns(agentKey string) int {
	if WrapupMaxTurnsOverride != nil {
		if v, ok := WrapupMaxTurnsOverride(agentKey); ok && v > 0 {
			return v
		}
	}
	return WrapupTurnsDefault(agentKey)
}

// wrapupSettlement builds the settlement config for an agent's run. Prompt and the
// turn budget are admin-editable per agent; disabled tools are code-owned policy so
// a user can't edit away the "stop probing" guardrail. Resolved fresh each run
// (reads DB live), so edits apply on the next run without a restart.
func wrapupSettlement(agentKey string, disabledTools []string) *harness.Settlement {
	return &harness.Settlement{
		Prompt:        resolveWrapup(agentKey),
		DisabledTools: disabledTools,
		MaxTurns:      resolveWrapupTurns(agentKey),
	}
}

// ---------- Task-level timeout wrap-up prompts ----------
//
// Separate from per-run wrap-up prompts: per-run means "this run's budget is
// exhausted", whereas task timeout means "the whole task has reached its deadline
// and is about to end". Their semantics are often opposite (especially for
// planner: per-run says "don't stop planning", while task timeout says "stop
// planning and make final goal judgments"). Configured only for worker/planner.

// WrapupTaskTimeoutOverride and WrapupTaskTimeoutTurnsOverride are DB overrides
// for task-timeout wrap-up prompts and turn budgets (wired to
// agents.task_timeout_wrapup_prompt / _max_turns, worker/planner only).
var (
	WrapupTaskTimeoutOverride      func(agentKey string) (string, bool)
	WrapupTaskTimeoutTurnsOverride func(agentKey string) (int, bool)
)

var taskTimeoutWrapupDefaults = map[string]string{
	"worker":  workerTaskTimeoutDefault,
	"planner": plannerTaskTimeoutDefault,
}

const workerTaskTimeoutDefault = "**The entire task has reached its timeout limit and is about to end** (this is not just your per-run budget—the whole exploration has reached its deadline). This is your final chance: (1) persist **all** identified results that have not yet been written back—new assets via insert_assets, exploration conclusions/facts via record_fact, confirmed vulnerabilities via report_finding; (2) do not run any new commands or probes; (3) **finish with a single plain-text sentence** summarizing your key conclusions for this intent."

const plannerTaskTimeoutDefault = "**The entire task has reached its timeout limit and is about to end** (not just this round—the whole task is terminating). Based on **all** current facts and findings, make your final goal evaluation: call prove_goal to mark any goal proven by evidence as met (do not miss any). **Do not generate any new intents** (any dispatched intents will no longer be executed). Stop immediately after evaluation without outputting summary text."

// TaskTimeoutWrapupDefault returns the built-in default task-timeout wrap-up
// prompt for an agent key (used by the admin UI as placeholder / restore default).
func TaskTimeoutWrapupDefault(agentKey string) string {
	return taskTimeoutWrapupDefaults[agentKey] // unconfigured agents (mainagent/chat) return empty string
}

// resolveTaskTimeoutWrapup resolves the task-timeout wrap-up prompt: non-empty DB
// override takes precedence over the built-in default. An empty string means the
// agent has no task-timeout prompt (non-worker/planner), so callers should fall
// back to the per-run prompt.
func resolveTaskTimeoutWrapup(agentKey string) string {
	if WrapupTaskTimeoutOverride != nil {
		if t, ok := WrapupTaskTimeoutOverride(agentKey); ok && strings.TrimSpace(t) != "" {
			return t
		}
	}
	return TaskTimeoutWrapupDefault(agentKey)
}

func resolveTaskTimeoutTurns(agentKey string) int {
	if WrapupTaskTimeoutTurnsOverride != nil {
		if v, ok := WrapupTaskTimeoutTurnsOverride(agentKey); ok && v > 0 {
			return v
		}
	}
	return resolveWrapupTurns(agentKey) // default to the per-run turn budget
}

// wrapupSettlementForTask builds settlement for a worker/planner run that is aware
// of the task deadline. See §5 of the design doc:
//   - clamped=true  -> this run was clamped by the task deadline: ending on Timeout
//     means the task deadline arrived -> use the task-timeout prompt; ending on
//     MaxTurns means the turn budget ran out inside the clamped window while the
//     task still has time left -> fall back to the per-run prompt.
//   - clamped=false -> the task deadline is still far away: both reasons use the
//     per-run prompt (degenerating to wrapupSettlement).
//
// Passing PromptByReason to the harness picks the prompt at settlement time based
// on the actual terminal reason, avoiding build-time mismatches.
func wrapupSettlementForTask(agentKey string, disabledTools []string, clamped bool) *harness.Settlement {
	perRun := resolveWrapup(agentKey)
	st := &harness.Settlement{
		Prompt:        perRun, // fallback (also used for both reasons when not clamped)
		DisabledTools: disabledTools,
		MaxTurns:      resolveWrapupTurns(agentKey),
	}
	if clamped {
		if tt := resolveTaskTimeoutWrapup(agentKey); tt != "" {
			st.PromptByReason = map[harness.TerminalReason]string{
				harness.ReasonTimeout:  tt,     // task deadline reached
				harness.ReasonMaxTurns: perRun, // turn budget exhausted while task still has time
			}
			st.MaxTurns = resolveTaskTimeoutTurns(agentKey)
		}
	}
	return st
}
