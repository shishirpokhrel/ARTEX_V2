---
name: tls-service-posture
description: Assess approved TLS services through normal handshakes and configuration evidence.
---

# Review TLS Service Posture

## When to use

Use for authorized HTTPS or other TLS endpoints where the service owner wants certificate, protocol, and cipher configuration checked. Agree on hostnames, ports, source vantage points, and request rate before connecting.

## Low-impact workflow

1. Inventory the in-scope hostname, port, expected certificate authority, load balancer or CDN, and deployment regions. Include the correct SNI name for each endpoint.
2. Perform a small number of ordinary TLS handshakes from approved vantage points. Record the selected protocol and cipher, certificate chain, validity, hostname match, and relevant revocation or renewal configuration.
3. Read server or gateway configuration where available to identify enabled protocol and cipher suites beyond those selected by one client.
4. Compare the observed state with the organization's baseline and current TLS guidance; confirm any exception with the service owner.

## Confirmation and false positives

Confirm a gap when an approved endpoint actually permits a disallowed protocol or cipher, or presents an invalid identity for its intended hostname. One handshake does not enumerate every offered suite. SNI omissions, intercepting proxies, CDN edges, and geographic routing can make a result appear inconsistent.

## Report and stop

Report the hostname, port, SNI, vantage point, handshake evidence, and affected edge or configuration. Do not run renegotiation or exhaustion tests, high-rate sweeps, or certificate substitution against live users. Stop after confirming the configuration difference.

## References

- [IETF RFC 9325: Recommendations for Secure Use of TLS and DTLS](https://www.rfc-editor.org/rfc/rfc9325.html)
- [OWASP Transport Layer Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)
