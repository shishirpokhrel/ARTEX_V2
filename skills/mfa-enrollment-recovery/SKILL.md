---
name: mfa-enrollment-recovery
description: "Verify MFA enrollment, factor changes, and recovery with dedicated test accounts."
---

# Verify MFA Enrollment and Recovery

## When to use

Use when an application requires MFA for sign-in or sensitive actions and exposes enrollment, replacement, backup-code, remembered-device, or account-recovery flows. Use dedicated accounts whose factors can be restored after testing.

## Low-impact workflow

1. Map each in-scope authentication and recovery route, including alternate clients or APIs. Record where a factor is expected and where reauthentication is required.
2. Enroll one test factor and record the expected state. Check one normal sign-in, one factor-change attempt, and one recovery-code use with the same owned account; observe whether each path enforces the documented second factor or equivalent recovery proof.
3. Verify that a recovery code is single-use and that factor replacement invalidates old recovery material according to policy. Avoid repeated OTP attempts or rate-limit testing on production.
4. Compare the resulting session and audit events with the intended account state; restore the test account's factor at the end.

## Confirmation and false positives

Confirm a bypass only when an owned account reaches the protected state through a route that should require a second factor but did not. A remembered-device exception, risk-based challenge, or preapproved recovery path may be intentional; check policy and logs before reporting. A missing prompt by itself is insufficient if no privileged session or state change occurred.

## Report and stop

Report the route, factor state, expected challenge, actual protected action, and minimal redacted evidence. Stop after one proven bypass. Do not guess codes, lock accounts, enroll factors on other users, or retain recovery secrets.

## References

- [OWASP Multifactor Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Multifactor_Authentication_Cheat_Sheet.html)
