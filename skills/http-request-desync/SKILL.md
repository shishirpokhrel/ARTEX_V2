---
name: http-request-desync
description: Assess HTTP request-boundary disagreement through configuration and isolated lab evidence.
---

# Review HTTP request desynchronization

## When to use

Use for a service with multiple HTTP parsers, such as a CDN or reverse proxy forwarding to an application server, especially where HTTP/2 is translated to HTTP/1.1. Shared connection queues make active probes hazardous outside an isolated test environment.

## Low-impact workflow

1. Diagram each proxy, gateway, and backend parser, including protocol versions, connection reuse, and request normalization. Record the exact deployed builds and relevant vendor fixes.
2. Review configuration and implementation evidence for rejection of ambiguous message lengths, invalid headers, and malformed protocol transitions. Compare frontend and backend error handling.
3. If a dedicated lab reproduces the production topology, use bounded, uniquely marked test traffic on a connection used only by the assessment team. Correlate edge and backend logs to see whether both parsers agree on request boundaries.
4. Do not send conflicting-length or queue-poisoning probes to production or shared staging traffic. If only version/configuration evidence is available, report exposure or uncertainty accordingly.

## Confirmation and false positives

Confirm desynchronization only when the two parsers demonstrably disagree on one test request's boundary in the isolated environment. A timeout, 400 response, HTTP/2 downgrade, or scanner alert alone is insufficient. Establish whether the lab matches the deployed routing path before transferring the conclusion.

## Report and stop

Record topology, parser builds, normalization rules, bounded lab evidence, and production applicability. Stop before any cross-user response effect, cache poisoning, or unauthorized backend request.

## References

- [OWASP WSTG: HTTP Request Smuggling](https://wstg.owasp.org/latest/4-Web_Application_Security_Testing/07-Injection/16-HTTP_Request_Smuggling/)
