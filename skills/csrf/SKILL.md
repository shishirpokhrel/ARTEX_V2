---
name: csrf
description: Verify CSRF (Cross-Site Request Forgery) in authorized browser workflows through controlled state-change tests.
---

# Verify CSRF

## When to use

Use when an in-scope browser workflow relies on automatically sent cookies or HTTP authentication for state changes. Test only with owned accounts and reversible actions such as a harmless preference change.

## Verification workflow

1. Establish the normal operation baseline: method, content type, cookie `SameSite` setting, CSRF token, `Origin` and `Referer` checks, and server-side state before and after.
2. From a controlled second origin, submit a browser request for the approved test action. Observe credentials actually sent by the browser, preflight behavior, redirects, and server response.
3. Check relevant variants one at a time: missing or incorrect token, mismatched origin, top-level navigation, or simple form submission. Re-query server-side state after each trial.

## Confirmation and false positives

Confirm only when a cross-site request under real browser conditions carries the test user's session and causes an unintended state change. A missing token field, CORS error, HTTP 200, or frontend success message alone is insufficient. Recheck `SameSite`, token binding, origin enforcement, idempotency, and any required user confirmation.

## Report and stop

Report source and target origins, browser conditions, sent credentials, expected and observed state, minimum reproduction, and before/after evidence. Mask cookies and tokens. Stop after the first confirmation; do not test transfers, password changes, key creation, or other users' accounts without separate explicit authorization and isolation.

## References

- [OWASP Cross-Site Request Forgery Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)
