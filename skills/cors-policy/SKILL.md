---
name: cors-policy
description: "Verify browser cross-origin read permissions using test-owned data."
---

# Verify CORS Policy

## When to use

Use when an in-scope browser-facing API returns private data and its CORS policy may allow an unintended origin to read it. CORS controls browser read access; it does not replace server-side authorization or CSRF protection.

## Low-impact workflow

1. Identify one harmless endpoint containing test-owned private data and record its expected allowed origins and credential mode.
2. Make ordinary requests with an approved origin and one assessment-controlled unapproved origin. Record `Access-Control-Allow-Origin`, `Access-Control-Allow-Credentials`, and `Vary` behavior without sending secrets to an external site.
3. If headers suggest a problem, use an isolated browser page on the approved assessment origin to check whether the browser can actually read the test response while the test account is authenticated.
4. Compare anonymous and authenticated behavior, and check CDN or proxy responses separately if they alter CORS headers.

## Confirmation and false positives

Confirm when a browser at an unintended origin can read data belonging to the test account under the relevant credential policy. A permissive header on a public endpoint, a command-line request that ignores browser rules, or an echoed origin without credentials and readable sensitive data is insufficient. Account for preflight and SameSite cookie behavior.

## Report and stop

Report the endpoint, origin, credential state, browser-readable test data, and minimal response headers. Stop after one confirmed read. Do not exfiltrate real user data or use third-party origins you do not control.

## References

- [OWASP WSTG: Testing Cross Origin Resource Sharing](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/11-Client-side_Testing/07-Testing_Cross_Origin_Resource_Sharing/)
