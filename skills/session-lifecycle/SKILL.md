---
name: session-lifecycle
description: "Verify session rotation, expiration, and logout with owned sessions."
---

# Verify Session Lifecycle

## When to use

Use for cookie or server-side session controls around login, privilege changes, logout, and inactivity. This is separate from JWT claim and signature checks. Work with a dedicated account and a harmless test resource.

## Low-impact workflow

1. Record a pre-login session identifier and the authenticated session identifier in a controlled browser profile. Check whether login and privilege elevation rotate the identifier as required by policy; keep values out of shared evidence.
2. Use a second controlled browser profile to verify that the session belongs only to the intended account and that cookie attributes match the transport and cross-site policy.
3. Log out once, then replay the old session only against a harmless, test-owned read endpoint. Observe server-side invalidation rather than merely whether the browser removed its cookie.
4. If the approved test window permits, observe inactivity and absolute timeout with one session; avoid creating large numbers of concurrent sessions.

## Confirmation and false positives

Confirm a session lifecycle flaw when an old session remains authorized after required invalidation, or a pre-login identifier persists across authentication in a way that permits fixation. Account for SSO reauthentication, intentionally independent sessions, grace windows, and cached pages. A cookie value changing is not proof that the old server-side session was invalidated.

## Report and stop

Report the state transition, expected invalidation, one minimal post-transition request, and redacted outcome. Stop after confirmation. Never include live session values in the report or test other users' sessions.

## References

- [OWASP WSTG: Testing for Session Fixation](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/06-Session_Management_Testing/03-Testing_for_Session_Fixation/)
- [OWASP WSTG: Testing for Logout Functionality](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/06-Session_Management_Testing/06-Testing_for_Logout_Functionality/)
