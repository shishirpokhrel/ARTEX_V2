package server

import (
	"time"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

// Server-side resolution of the retry policy (see the LLM retry design doc). Across the 5 layers:
//   - Connect / Empty response / Same-provider safe window are endpoint-scoped, so each LLM profile
//     can override the global default (leaving a field empty on a profile inherits global; leaving
//     global empty uses the built-in default);
//   - Circuit breaker / Intent replay are process-wide with a single global setting.
//
// The global policy reads one settings row from the DB; all call sites are on low-frequency paths
// (building providers, work finalization, saving settings), so an extra cache layer isn't warranted.
// Circuit-breaker parameters are the exception — they are read on every failure path, so
// applyRetryPolicy pushes them into the Registry.

// retryPolicy reads the global policy; a nil DB yields the zero policy (all
// layers on their built-in defaults).
func (s *Server) retryPolicy() db.LLMRetryPolicy {
	if s.m == nil || s.m.pg == nil {
		return db.LLMRetryPolicy{}
	}
	return s.m.pg.LLMRetryPolicy()
}

// resolveRetry layers one profile's override on top of the global policy and
// converts the result into the form agent.Config carries. Rules combine field by
// field, so a profile that only pins an interval still inherits the global count.
func resolveRetry(o db.RetryOverride, pol db.LLMRetryPolicy) agent.RetryConfig {
	connect := o.Connect.Or(pol.Connect)
	empty := o.Empty.Or(pol.Empty)
	stream := o.Stream.Or(pol.Stream)
	return agent.RetryConfig{
		// Keep the original "0 = default / negative = disabled" semantics for attempt counts:
		// the SDK's MaxRetries / EmptyResponseRetries use the exact same convention, so let it resolve them.
		ConnectAttempts: connect.Attempts, ConnectInterval: connect.Interval(),
		EmptyAttempts: empty.Attempts, EmptyInterval: empty.Interval(),
		StreamAttempts: stream.Attempts, StreamInterval: stream.Interval(),
	}
}

// applyProfileRetry fills cfg.Retry for a profile read from the DB.
func (s *Server) applyProfileRetry(cfg *agent.Config, p *db.LLMProfile) {
	if p == nil {
		return
	}
	cfg.Retry = resolveRetry(p.Retry, s.retryPolicy())
}

// Circuit-breaker (failover cooldown) defaults match llmpool's built-ins — overridden only when
// explicitly configured by the user. Intent replay defaults live in engine.go
// (modelErrorRetries / modelErrorRetryBackoff).

// applyRetryPolicy pushes the process-wide layers of the policy into the objects
// that consume them on a hot path: the circuit-breaker registry. Called at
// startup and whenever the policy is saved.
func (s *Server) applyRetryPolicy() {
	pol := s.retryPolicy()
	if s.llmHealth != nil {
		s.llmHealth.SetPolicy(pol.Breaker.Attempts, pol.Breaker.Interval())
	}
}

// modelErrorRetryPolicy resolves the intent-level replay knobs (layer ⑤): how
// many times a model_error work is re-run and how long to back off between runs.
func (e *Engine) modelErrorRetryPolicy() (retries int, backoff time.Duration) {
	retries, backoff = modelErrorRetries, modelErrorRetryBackoff
	if e == nil || e.m == nil || e.m.pg == nil {
		return retries, backoff
	}
	rule := e.m.pg.LLMRetryPolicy().Intent
	if rule.Attempts != 0 {
		retries = max(rule.Attempts, 0)
	}
	if d := rule.Interval(); d > 0 {
		backoff = d
	}
	return retries, backoff
}

// emptyTurnNudgeLimit resolves how many empty-turn continuations one work may
// inject (see steerHooks.Stop). It deliberately reuses layer 2's knob — "empty
// response retry attempts": both address the same problem with two mechanisms.
// The SDK layer handles "no content blocks yielded at all" by re-sending the exact
// same request; this layer handles "thinking only, with neither body text nor tool
// calls" by appending a continuation instruction so the model keeps going with its
// existing thinking (re-sending verbatim wouldn't help when the stall is caused by
// context shape). The emptiness criteria differ because the SDK checks whether any
// event was yielded and thinking deltas count as events — yet when users configure
// "empty response retries", they mean "try again if the model produces no substantive
// output", so sharing one count across both layers matches that mental model.
//
// Reads the global policy rather than a single profile's override: a run may fail
// over to another profile mid-flight, whereas this is a total budget for the whole
// intent and should not change on endpoint switch. Semantics match the SDK's
// emptyRetries(): 0 = defaultEmptyTurnNudges; -1 (negative) = disable empty-turn
// continuation; >0 = use that value.
func (e *Engine) emptyTurnNudgeLimit() int {
	if e == nil || e.m == nil || e.m.pg == nil {
		return defaultEmptyTurnNudges
	}
	switch n := e.m.pg.LLMRetryPolicy().Empty.Attempts; {
	case n == 0:
		return defaultEmptyTurnNudges
	case n < 0:
		return 0
	default:
		return n
	}
}
