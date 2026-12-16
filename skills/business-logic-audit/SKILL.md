---
name: business-logic-audit
description: "Audit business workflows, financial invariants, state machines, and concurrency/race conditions."
license: MIT
compatibility: ARTEX agents
---

# Business Logic & State-Machine Audit

Identify flaws in domain rules, multi-step workflows, financial calculations, quotas, and concurrent state transitions that automated scanners cannot detect.

## Core Review Areas

- **State-Machine Integrity**:
  - Verify server-side enforcement of valid state transitions (e.g., `draft -> pending -> paid -> fulfilled`). Ensure callers cannot skip steps (checkout -> confirmation without payment) or replay terminal states.
- **Financial & Quantitative Invariants**:
  - Check for negative quantities/prices, zero-amount edge cases, currency mismatch, floating-point rounding drift, client-trusted totals/discounts, and stacked promo/coupon reuse.
- **Concurrency & Race Conditions (TOCTOU)**:
  - Audit check-then-act sequences on balances, inventory, coupons, invite limits, withdrawals, and quota counters.
  - Require atomic database updates (`UPDATE accounts SET balance = balance - $1 WHERE id = $2 AND balance >= $1`), row locks (`SELECT ... FOR UPDATE`), unique constraints, or idempotency keys.
- **Trust in Client-Side State**:
  - Verify prices, roles, verification statuses, timestamps, and workflow step flags are computed or stored server-side rather than accepted from hidden fields, cookies, or request bodies.
- **Quota & Abuse Resistance**:
  - Check free-tier limits, referral rewards, trial resets, and bulk operations for repeat-abuse paths.

## Audit Workflow

1. Map the 3–5 highest-value business workflows (onboarding, checkout/payment, transfer/refund, privilege grant, export).
2. List the invariants that must *never* be violated (e.g., "balance never negative", "coupon redeemed once").
3. Trace code and DB transactions to find gaps where out-of-order, repeated, or parallel requests break an invariant.

## Deliverable Format

- **Invariant Matrix**: `Workflow | Security Invariant | Enforcement Point | Gap/Race Risk | Atomic Fix`.
- **Concurrency Verification**: Describe deterministic parallel integration test proving the invariant holds under race conditions.
