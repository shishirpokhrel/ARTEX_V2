package agent

import (
	"context"
	"errors"
	"fmt"
)

// AbortCause names why an agent run's context was cancelled. Every cancellation
// site should attach one so the activity trace can report the real initiator.
type AbortCause struct {
	Code  string
	Short string
	Text  string
}

func (c *AbortCause) Error() string { return c.Text }

func cause(code, short, text string) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: text}
}

// Causef builds a cause that includes runtime-specific detail.
func Causef(code, short, format string, args ...any) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: fmt.Sprintf(format, args...)}
}

var (
	// Task-level execution context.
	AbortPausedByUser = cause("paused_by_user", "User paused the task",
		"The user paused the task via the task control API (POST /api/tasks/{id}/control, action=pause). This Planner/Worker run was proactively cancelled; in-flight intents return to frontier(open) and will be re-claimed and executed from the beginning after resuming")
	AbortPausedByOrchestrator = cause("paused_by_orchestrator", "Orchestrator agent paused the task",
		"The orchestrator agent called the pause_task tool to pause this task. This Planner/Worker run was proactively cancelled; in-flight intents return to frontier(open) and will be re-executed after resuming")
	AbortTaskDeleted = cause("task_deleted", "Task was deleted",
		"The task is being deleted (DELETE /api/tasks/{id}), and the deletion barrier cancelled the running Planner, Workers, and Main Agent for this task; results from this run will no longer be used")
	AbortPausedOnReload = cause("paused_on_reload", "Backend restored the task's paused state",
		"On startup, the backend restored the task's paused state from the database. This run was cancelled; under normal circumstances no agents are running during recovery")
	AbortGoalMet = cause("goal_met", "Planner determined the task goal is met",
		"The Planner determined that the task goal has been achieved, marked the task as done, and cancelled remaining running Workers; those intents are marked as stopped rather than failed")
	AbortSettleDrainTimeout = cause("settle_drain_timeout", "Task timeout wrap-up wait time elapsed",
		"After the task reached its timeout, the engine waited for running Workers to wrap up gracefully, but the 90-second drain grace period was insufficient, so a hard cancel was issued; intents are marked as exhausted, while facts and assets already written during wrap-up are preserved")

	// Per-work context.
	AbortKilledByPlanner = cause("killed_by_planner", "Planner terminated this intent",
		"The Planner called kill_work to proactively terminate this intent, usually because the direction drifted or continuing has no remaining value; the intent is marked as stopped and will not be automatically re-claimed")
	AbortWorkPausedByUser = cause("work_paused_by_user", "User paused this Worker intent",
		"The user paused the running Worker. This call was cancelled and the intent transitioned to paused; all recorded intents, facts, findings, and activity logs are preserved, and it will execute from the beginning upon resume")
	AbortWorkCancelledByUser = cause("work_cancelled_by_user", "User deleted this Worker intent",
		"The user deleted the running Worker. This call was cancelled; once the Worker exits the write section, the server handles the intent according to the user's chosen deletion mode -- soft delete only marks it deleted while preserving all outputs, whereas hard delete cascades to remove the intent and downstream nodes supported solely by it")
	AbortWorkFinished = cause("work_finished", "Worker finished normally and released context",
		"The Worker finished normally and the engine released its context resources in detachWork. This is not a run interruption; if it appears in an interruption message, it indicates a race between cancellation and completion events")
	AbortPausedRaceGuard = cause("paused_race_guard", "Refused to start a new run while task is paused",
		"While the task is paused, the engine refuses to issue a new execution context to prevent a race between claim and pause from launching a Worker; claimed intents are returned to the frontier")

	// Main Agent and standalone conversation contexts.
	AbortChatStoppedByUser = cause("chat_stopped_by_user", "User stopped the current turn",
		"The user clicked Stop to proactively abort this Main Agent or Chat Agent turn. Activity logs already produced are preserved, and you can continue sending the next message")
	AbortChatPausedWithTask = cause("chat_paused_with_task", "Task pause aborted the Main Agent conversation",
		"When the user paused the task, the running Main Agent conversation was also cancelled. Activity logs already produced are preserved; this turn's message will not be replayed automatically after resuming the task")
	AbortChatTurnFinished = cause("chat_turn_finished", "Current turn finished normally and released context",
		"The current conversation turn finished normally and the server is releasing its context resources. This is not a run interruption; if it appears in an interruption message, it indicates a race between cancellation and completion events")

	// Process-level and per-run hard backstop.
	AbortShutdown = cause("shutdown", "Backend process is shutting down",
		"The backend process received SIGINT or SIGTERM and is restarting, updating, or shutting down. All running agents will be cancelled; any leftover running intents will be reset to open and re-executed after restart")
	AbortRunHardTimeout = cause("run_hard_timeout", "Per-run hard timeout backstop triggered",
		"A single run exceeded its soft wall-clock budget plus extra grace period, indicating a model request or tool call hung and prevented normal turn-boundary wrap-up. Check the last unreturned tool call before the interruption")
)

// AbortReason resolves the named cause attached to a cancelled run context.
func AbortReason(ctx context.Context) (code, short, text string, ok bool) {
	c := context.Cause(ctx)
	if c == nil {
		return "", "", "", false
	}
	var ac *AbortCause
	if errors.As(c, &ac) {
		return ac.Code, ac.Short, ac.Text, true
	}
	switch {
	case errors.Is(c, context.DeadlineExceeded):
		return "deadline_exceeded", "Upstream context reached deadline",
			"Upstream context reached deadline, but the setter did not attach a named cause via WithTimeoutCause: " + c.Error(), true
	case errors.Is(c, context.Canceled):
		return "canceled_no_cause", "Canceller did not attach a named cause",
			"Upstream context was cancelled, but the canceller did not attach a named cause via context.WithCancelCause; register a cause in agent/cancelcause.go and wire it at that cancellation site", true
	default:
		return "other", firstLine(c.Error(), 80), c.Error(), true
	}
}
