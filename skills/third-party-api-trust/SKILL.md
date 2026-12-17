---
name: third-party-api-trust
description: "Review validation and failure handling at outbound third-party API boundaries."
---

# Review Third-Party API Trust

## When to use

Use when an application consumes payment, identity, logistics, AI, or other external API responses. This skill checks how the application validates provider identity and data; use SSRF for attacker-chosen outbound destinations.

## Low-impact workflow

1. Map one approved provider integration, including outbound URL ownership, TLS verification, redirects, authentication, response schema, timeouts, and retries.
2. Review configuration and code or an approved test fixture for strict destination allowlists and response validation. Do not intercept or alter live provider traffic.
3. In a local or staging mock, return one benign but unexpected field, status, or redirect and observe whether the application rejects it safely. Keep all data synthetic.
4. Check that provider errors and stale responses cannot silently grant a privileged business outcome.

## Confirmation and false positives

Confirm when a controlled malformed or unauthenticated provider response crosses a documented trust boundary or causes an unauthorized test-state change. A permissive parser alone is not enough without a meaningful consequence. Distinguish approved provider failover from uncontrolled redirection.

## Report and stop

Report the integration, expected validation, synthetic response, observed test-state effect, and relevant configuration evidence. Stop after one proof. Do not manipulate real provider accounts, payments, or production traffic.

## References

- [OWASP API10:2023 Unsafe Consumption of APIs](https://api-security.owasp.org/editions/2023/en/0xaa-unsafe-consumption-of-apis/)
