---
name: grpc-security-audit
description: "Audit gRPC services: mTLS, interceptor auth/authz, protobuf validation, and server reflection."
license: MIT
compatibility: ARTEX agents
---

# gRPC Security Audit

Assess gRPC servers, clients, protobuf contracts, and service-mesh boundaries for transport security, per-RPC authorization, streaming safety, and input validation.

## Core Review Areas

- **Transport Security**:
  - Require TLS 1.2+/1.3 (prefer **mTLS** with short-lived SPIFFE/mesh certificates for service-to-service traffic); flag `insecure.NewCredentials()` / plaintext channels outside isolated local dev.
- **Authentication & Authorization Interceptors**:
  - Verify *both* Unary and Stream interceptors enforce authentication and authorization (common gap: auth only wired on unary interceptors while streaming RPCs bypass checks).
  - Validate caller identity from verified mTLS SAN/SPIFFE ID or signed metadata tokens; never trust raw `x-user-id` / `x-tenant-id` metadata headers unless strictly stripped/re-signed at a trusted mTLS boundary.
- **Protobuf Input & Message Bounds**:
  - Enforce explicit message size limits (`MaxRecvMsgSize` / `MaxSendMsgSize`), stream rate/concurrency limits, and field validation (e.g., `protovalidate` / `buf` constraints) including default zero-value handling.
- **Metadata, Reflection & Errors**:
  - Disable gRPC Server Reflection and debug/channelz services on untrusted or external-facing ports.
  - Map internal errors to clean gRPC status codes without leaking SQL/filesystem/internal host details.
  - Verify gRPC-Web / HTTP-transcoding gateways (Envoy/grpc-gateway) enforce CORS, header filtering, and auth parity.

## Deliverable Format

- **gRPC Audit Table**: `Service/RPC | Unary/Stream | Transport | Interceptor AuthZ | Bounds/Validation | Fix`.
