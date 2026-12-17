---
name: mass-assignment
description: Verify mass assignment in authorized create and update APIs by testing server-side enforcement of protected fields.
---

# Verify Mass Assignment

## When to use

Use when an API, GraphQL mutation, or form appears to bind client-supplied fields directly to a model. Focus on fields whose modification should be restricted by role, ownership, workflow state, or server-side calculation.

## Low-impact workflow

1. Identify a disposable test object, a low-privilege test account, the documented writable fields, and one protected field. Record a normal create or update request and the object's initial state.
2. Add only the protected field to an otherwise valid request. Choose a reversible value and isolated object; do not alter a production role, payment amount, or another user's resource.
3. Read the object back through an independent endpoint or approved server log. Compare persistent state, not just the mutation response. Test nested objects or an alternate content type only when the observed binding path warrants it.

## Confirmation and false positives
Confirm when a caller who lacks field-level permission can persist an unauthorized protected-field change. Capture the minimal request, role, object ownership, before/after state, and readback. An echoed field, client-side display change, accepted but ignored input, or intended user-editable field is insufficient. Rule out privileged test credentials, documented workflow transitions, and server-side recomputation.

## Report and stop

Report the endpoint, protected field, required authorization, observed persisted value, and the narrowest proven impact. Restore the test object where possible. Stop after reliable proof; do not escalate privileges or change financial or production records.

## References

- [OWASP Mass Assignment Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Mass_Assignment_Cheat_Sheet.html)
