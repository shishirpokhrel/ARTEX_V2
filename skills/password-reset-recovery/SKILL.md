---
name: password-reset-recovery
description: "Verify password reset and account recovery boundaries using owned test accounts."
---

# Verify Password Reset and Recovery

## When to use

Use when an in-scope service offers password changes, forgot-password links, recovery codes, or support-assisted recovery. Use only assessment-owned accounts and mailboxes. This skill tests recovery lifecycle; use the JWT/OIDC skill for token signature validation.

## Low-impact workflow

1. Record the expected recovery policy and create two test accounts with distinct mailboxes. Capture the ordinary reset flow without storing complete links or tokens in the report.
2. For one account, check whether a reset token is scoped to that account, expires as documented, and becomes unusable after a successful reset. Use a single replay of the now-used token against that same account.
3. Check whether changing the password or completing recovery revokes the previous session and whether alternate recovery paths enforce the intended identity proof. Use only the test account's sessions.
4. Compare responses for a known test address and a deliberately unregistered address without sending repeated requests or enumerating real users.

## Confirmation and false positives

Confirm when a used or expired recovery token still changes a test account, a recovery path bypasses the documented identity check, or an old session retains access contrary to policy. A different response message alone is an enumeration clue, not an account takeover. Account for email delivery delay, token grace periods, and explicit session-retention policy.

## Report and stop

Report the recovery path, expected policy, minimal request sequence, test-account outcome, and redacted evidence. Stop after one reproducible boundary failure. Do not reset or probe other users' accounts, guess tokens, or flood email delivery.

## References

- [OWASP WSTG: Testing for Weak Password Change or Reset Functionalities](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/04-Authentication_Testing/09-Testing_for_Weak_Password_Change_or_Reset_Functionalities/)
- [OWASP Forgot Password Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)
