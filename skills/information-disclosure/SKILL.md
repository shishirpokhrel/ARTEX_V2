---
name: information-disclosure
description: "Verify Information Disclosure within an authorized scope by checking access boundaries and sensitive response content."
---

# Verify Information Disclosure

## When to use

Use this skill when responses, errors, client artifacts, exports, or caches may expose internal or sensitive information to a party that should not receive it. Identify the data, recipient, and intended access boundary; a filename or version string alone is not proof.

## Low-impact workflow

1. Confirm scope and data classification. Prefer known endpoints, approved client assets, and harmless seeded test data.
2. Compare the same request as an anonymous user, a lower-privilege user, and the owner where applicable. A single harmless malformed or boundary input can test error details. Inspect response bodies, headers, downloads, and cache behavior.
3. When suspected sensitive content appears, retain only the minimum excerpt needed to prove exposure and redact it promptly. Do not download full backups, test exposed credentials, or access related systems.

## Confirmation and false positives

Confirm with a specific restricted field or record, an unauthorized recipient, a stable minimal response, and evidence of the intended access rule. Rule out a disguised error page with HTTP 200, public documentation or source maps without sensitive data, non-sensitive version details, stale caches, and content visible only to an authorized account. A response-length difference is not enough.

## Report and stop

Report the location, recipient, data category, expected boundary, minimal redacted evidence, and reproduction conditions. Stop collecting if live secrets, personal data, or bulk records appear; record only necessary metadata and report promptly.

## References

- [OWASP WSTG v4.2: Information Gathering](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/01-Information_Gathering/)
- [OWASP WSTG v4.2: Error Handling](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/08-Testing_for_Error_Handling/)
