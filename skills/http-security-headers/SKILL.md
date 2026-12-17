---
name: http-security-headers
description: "Review route-specific browser security headers against the application's threat model."
---

# Review HTTP Security Headers

## When to use

Use for browser-facing routes where transport, content execution, framing, MIME handling, or referrer behavior matters. Treat headers as defense settings; a missing header is not automatically an exploitable vulnerability.

## Low-impact workflow

1. Select representative public, authenticated, and sensitive routes. Record the intended browser behavior, TLS termination point, and any legitimate embedding or cross-origin requirement.
2. Read normal responses and redirects for HSTS, CSP, `X-Content-Type-Options`, `Referrer-Policy`, framing policy, and relevant cookie attributes. Check whether the edge and origin disagree.
3. Compare the actual policy with the application's documented behavior and a harmless test page or resource. Avoid modifying the server policy or injecting script to test it.
4. Assess the specific threat the gap permits, such as framing of a sensitive action or execution from an unintended script origin, using the matching focused skill when needed.

## Confirmation and false positives

Confirm a finding when a missing or ineffective header enables a concrete in-scope security boundary failure. Do not report a generic scanner checklist, an intentionally public cross-origin resource, or a header that is superseded by an effective policy. Consider browser support and deployment behind proxies.

## Report and stop

Report the route, observed response headers, expected policy, browser-relevant consequence, and minimal evidence. Stop at configuration and benign browser verification; do not run exploit payloads merely to demonstrate a header gap.

## References

- [OWASP HTTP Headers Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/HTTP_Headers_Cheat_Sheet.html)
