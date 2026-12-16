---
name: api-gateway-audit
description: "Audit API gateways and reverse proxies: path normalization, header trust, routing, and rate limits."
license: MIT
compatibility: ARTEX agents
---

# API Gateway & Reverse Proxy Audit

Review reverse proxies, ingress controllers, CDNs, and API gateways (Nginx, Envoy, Kong, APISIX, AWS API Gateway, Spring Cloud Gateway) for routing mismatches, header spoofing, and enforcement bypasses.

## Core Review Areas

- **Path Normalization & Routing Consistency**:
  - Check for parser differentials between gateway route matching and backend routing (encoded slashes `%2F`, dot segments `/../`, trailing slashes, case sensitivity, semicolon matrix parameters `;` in Java/Tomcat/Spring).
  - Ensure deny-by-default routing so unmapped internal/actuator/admin paths are never forwarded accidentally.
- **Trusted Header Sanitization**:
  - Verify edge proxies strip and overwrite client-supplied forwarding and identity headers (`X-Forwarded-For`, `X-Real-IP`, `X-Forwarded-Host`, `X-Forwarded-Proto`, `X-Original-URL`, `X-Rewrite-URL`, internal `X-User-*` headers).
  - Confirm backend services trust proxy headers *only* from explicit upstream proxy CIDRs/mTLS peers.
- **Request Smuggling & Protocol Hygiene**:
  - Ensure consistent HTTP/1.1 vs HTTP/2 framing, reject ambiguous `Content-Length` + `Transfer-Encoding` requests, enforce strict header/body size limits, and disable unnecessary HTTP/2 downgrade pitfalls.
- **Policy Enforcement & Resilience**:
  - Verify centralized TLS termination, WAF/rate-limiting rules, CORS consistency, timeouts, and circuit breaking.
  - Check that gateway management/admin APIs are isolated on private networks with strong authentication.

## Deliverable Format

- **Gateway Configuration Matrix**: `Layer/Route | Control | Observed Config | Differential Risk | Hardening Change`.
