---
name: browser-storage
description: "Verify sensitive client-side storage and cleanup in a controlled browser profile."
---

# Verify Browser Storage

## When to use

Use when an application stores account data, tokens, drafts, or offline content in browser-managed storage. This skill focuses on persistence and access in the client, not general server-side information disclosure.

## Low-impact workflow

1. Use a dedicated browser profile and assessment-owned account. Record the data classes that the application is expected to store for its offline or session features.
2. Inspect `localStorage`, `sessionStorage`, IndexedDB, Cache Storage, and service-worker caches before login, after a harmless test action, and after logout. Record names and redacted data types rather than full secrets.
3. Close and reopen the profile once to distinguish session-only storage from persistence. If shared-device behavior is in scope, switch to a second owned account in the same profile and check for cross-account display of seeded test data.
4. Compare the result with the application's explicit offline and logout policy.

## Confirmation and false positives

Confirm when sensitive test data or a still-usable credential persists contrary to policy, or one test account can read another's locally cached data. A storage key name, an encrypted opaque value, or intentional offline data alone is not sufficient. Account for browser privacy modes and normal cache cleanup timing.

## Report and stop

Report the storage mechanism, data category, account transition, expected deletion boundary, and minimal redacted evidence. Stop at the first proven boundary failure. Do not copy live tokens or inspect other users' browser profiles.

## References

- [OWASP WSTG: Testing Browser Storage](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/11-Client-side_Testing/12-Testing_Browser_Storage/)
