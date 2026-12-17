---
name: mobile-local-data
description: Check whether a mobile app exposes sensitive data in local storage, logs, or backups using test data.
---

# Review Mobile Local Data

## When to use

Use for an authorized mobile-app assessment on a controlled device and a production-equivalent build. Use a test account and synthetic identifiers, tokens, and documents; never collect real user data to demonstrate a storage issue.

## Low-impact workflow

1. Define the test data and the app's intended retention rules. Record build type, platform version, account, and device controls.
2. Exercise the ordinary sign-in, offline, logout, and reinstall flows with synthetic markers. Inspect only the test app's sandbox, caches, preferences, logs, clipboard use, and backup eligibility through approved device tooling.
3. Check whether sensitive test markers remain readable after the flow that should remove or protect them. Compare observed storage with the app's threat model and platform encryption or backup settings.
4. Reproduce once with a clean test profile if instrumentation or a debug build may have changed behavior.

## Confirmation and false positives

Confirm when a protected test marker is recoverable by an actor or backup path outside the approved security boundary. A file's presence alone is insufficient if platform protection and access controls satisfy the threat model. Debug logging, test instrumentation, and device-owner privileges may not represent the release build or ordinary attacker access.

## Report and stop

Report the build, device state, storage location category, test-marker lifecycle, access path, and expected control. Redact all account identifiers and tokens. Do not inspect other apps, other users' backups, or production data; stop when the test marker proves the boundary.

## References

- [OWASP MASVS-STORAGE](https://mas.owasp.org/MASVS/05-MASVS-STORAGE/)
- [OWASP Mobile Application Security Testing Guide](https://mas.owasp.org/MASTG/)
