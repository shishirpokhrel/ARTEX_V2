---
name: bfla
description: "Verify BFLA (Broken Function Level Authorization) in an authorized scope with approved role accounts."
---

# Verify BFLA

## When to use

Use this skill when a lower-privilege user may invoke a function reserved for an administrator, staff member, or another role. Test server-side authorization for a role and action. A visible menu item or an accessible admin page does not prove that the protected function executed.

## Low-impact workflow

1. Establish the intended role rule. Prepare approved high- and low-privilege accounts and a disposable test resource. Choose a read-only function or a reversible action.
2. Capture the high-privilege baseline. Replay the same function request as the low-privilege account while changing only the identity credential. Compare an anonymous request when useful. Follow the actual execution path, including an API, GraphQL resolver, or background job if one is involved.
3. If the response claims success, verify restricted data or the final state of the test resource. Do not trigger deletion, refunds, messages, or tasks that affect real users.

## Confirmation and false positives

Confirm when the low-privilege account receives data reserved for a higher role or completes a protected action with a verified effect. Record the role rule, minimal requests, responses, and before/after state. Rule out an account that actually has the entitlement, a function intentionally open to all roles, mock data, a frontend shell, and a request accepted but rejected at execution. HTTP 200 or 201 is not enough.

## Report and stop

Report the function, role matrix, expected and actual authorization, minimal reproduction, and redacted evidence. Mark insufficient evidence as unconfirmed. Stop at the first confirmed result; if proof would require a high-impact action, report the available evidence instead.

## References

- [OWASP API5:2023 Broken Function Level Authorization](https://api-security.owasp.org/editions/2023/en/0xa5-broken-function-level-authorization/)
