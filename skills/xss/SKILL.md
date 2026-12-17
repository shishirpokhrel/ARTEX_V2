---
name: xss
description: Verify XSS (Cross-Site Scripting) in an authorized application and distinguish actual browser execution from reflection.
---

# Verify XSS

## When to use

Use when in-scope input may reach an HTML page, DOM API, rich text view, SVG, or frontend template. Distinguish reflected, stored, and DOM-based behavior. Use only owned test accounts and pages that other users cannot encounter.

## Verification workflow

1. Trace the input source to its final sink. Classify the context as HTML text, attribute, URL, script, CSS, or DOM API. Record output encoding, sanitization, CSP, and Trusted Types behavior.
2. Place a unique plain-text marker first to establish where the input appears. Then use a minimal, no-network effect in your own browser session, such as changing only the page title, to test execution in that context. Change one input at a time.
3. For stored content, use an owned test object and remove it afterward. For DOM behavior, record the navigation or event that triggers the sink.

## Confirmation and false positives

Confirm only when injected code executes in the target origin's browser context and the execution can be tied to the unique marker. Reflected text, escaped markup, a browser extension alert, or code run manually in developer tools is insufficient. Check whether CSP actually blocks execution and whether the content only appears in JSON, comments, or inert nodes.

## Report and stop

Report the source, sink, context, minimal trigger, browser evidence, protective control behavior, and exposure scope. Do not read or transmit cookies, tokens, or user data. Stop after confirming execution and remove stored test content.

## References

- [OWASP Cross Site Scripting Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html)
