---
name: race-condition
description: "Verify a Race Condition in an authorized scope by testing a business invariant on disposable resources."
---

# Verify Race Conditions

## When to use

Use this skill when concurrent requests may break a one-time-use, quota, inventory, approval, or similar invariant. Judge the persisted business state, not the number of success responses.

## Low-impact workflow

1. Agree on the invariant, test allowance, and rollback path. Use an isolated environment or a disposable resource, and record its initial state.
2. Run sequential requests first to learn the expected result of a second call. Then send the smallest concurrent pair against the same controlled resource. Record request IDs, timing, responses, and idempotency keys. Do not automatically increase concurrency or use real transactions.
3. After processing settles, query the authoritative state or ledger. Check for duplicate fulfillment, excess balance or quota, or two commits that should be mutually exclusive.

## Confirmation and false positives

Confirm only when concurrency causes a defined invariant to fail persistently, supported by the exact request set and before/after state. Rule out duplicate UI or cache displays, eventual consistency, client or gateway retries, a rolled-back transaction, and a workflow that legitimately permits repeated use. A pair of successful HTTP responses alone is insufficient.

## Report and stop

Report the invariant, test resource, sequential baseline, concurrent request count, final state, impact, and recoverability. Stop after reliable evidence. If a small pair does not reproduce the issue, record that limit and end the run without increasing production load.

## References

- [OWASP WSTG v4.2: Business Logic Testing](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/10-Business_Logic_Testing/)
