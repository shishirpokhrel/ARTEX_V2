---
name: clickjacking
description: "Verify frame restrictions for sensitive application actions."
---

# Verify Clickjacking Exposure

## When to use

Use when a browser page exposes a security-relevant action that could be framed by an untrusted site. A page being frameable is not automatically a finding; identify the action and the user's trust boundary.

## Low-impact workflow

1. Select a harmless action on an assessment-owned account and document which origins are legitimately allowed to embed its page.
2. Inspect the response's `Content-Security-Policy` `frame-ancestors` directive and `X-Frame-Options`, including redirects and alternate routes to the action.
3. In an isolated local page, load the target in an iframe from one unapproved origin. Observe whether the browser renders the action; do not induce another person to click or submit a consequential action.
4. Check whether the same action is protected by reauthentication, user confirmation, or another control that changes the exploitability assessment.

## Confirmation and false positives

Confirm exposure when an untrusted origin can frame a security-relevant action and the user could be induced to operate it without the intended context. A frameable public page, a blocked frame, or a screenshot without a meaningful action is insufficient. Check whether CSP and X-Frame-Options conflict across supported browsers.

## Report and stop

Report the route, action, allowed-origin policy, observed browser framing result, and relevant headers. Stop after the local test. Do not host a lure for real users or perform state-changing clicks on their behalf.

## References

- [OWASP Clickjacking Defense Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Clickjacking_Defense_Cheat_Sheet.html)
