---
name: api-resource-limits
description: "Review API size, rate, and cost controls without stress testing production."
---

# Review API Resource Limits

## When to use

Use when an API supports pagination, uploads, batch requests, expensive queries, or third-party calls whose cost should be bounded. This is a configuration and test-environment review, not permission to perform denial-of-service testing.

## Low-impact workflow

1. Identify the resource dimensions for one approved operation: request size, page size, batch count, query cost, timeout, rate, and downstream quota.
2. Read gateway, application, and provider limit configuration plus recent aggregate metrics. Record the intended limit and whether it applies per account, token, tenant, and source.
3. In staging only, verify a low-cost boundary with one normal request and one minimally over-limit request when the configured limit is small and the owner has approved that test. Otherwise rely on configuration and logs. Do not use concurrent requests, large payloads, or production load to infer capacity.
4. Confirm the rejection mode, retry guidance, and that one test identity cannot bypass the limit through an ordinary alternate API route.

## Confirmation and false positives

Confirm a control gap when configuration or bounded staging evidence shows a relevant resource dimension has no effective limit and the operation can consume disproportionate resources. A theoretical unbounded parameter or a missing `429` on one normal request is not proof of exploitable resource exhaustion. Account for upstream limits and paid-plan differences.

## Report and stop

Report the operation, resource dimension, expected and observed limit, configuration evidence, and estimated impact. Stop before causing degraded service. Never run floods, deep recursive queries, or high-cost requests on production.

## References

- [OWASP API4:2023 Unrestricted Resource Consumption](https://api-security.owasp.org/editions/2023/en/0xa4-unrestricted-resource-consumption/)
