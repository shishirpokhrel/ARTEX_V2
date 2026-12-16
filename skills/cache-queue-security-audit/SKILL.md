---
name: cache-queue-security-audit
description: "Audit Redis, Memcached, Kafka, and RabbitMQ: auth, TLS, tenant key isolation, and cache poisoning."
license: MIT
compatibility: ARTEX agents
---

# Cache & Message Queue Security Audit

Evaluate in-memory caches (Redis, Valkey, Memcached), CDNs/HTTP caches, and message brokers (Kafka, RabbitMQ, SQS, NATS) for authentication, encryption, isolation, and poisoning risks.

## Core Review Areas

- **Broker & Store Hardening**:
  - Enforce authentication (Redis ACLs / SASL / mTLS), TLS in transit, and private-network-only binding (never exposed to public internet).
  - Disable dangerous Redis administrative commands (`FLUSHALL`, `CONFIG`, `EVAL`/`SCRIPT` if unused, `MODULE`) for application ACL users.
- **Tenant & Key Isolation**:
  - Verify cache keys and queue topics include explicit tenant/user/auth context so one tenant's cached response or session is never served to another.
  - Ensure sensitive or user-specific HTTP responses set `Cache-Control: private, no-store` and proper `Vary` headers to prevent shared CDN/proxy cache deception or cache poisoning.
- **Message Integrity & Serialization**:
  - Use safe data-only schemas (JSON/Protobuf/Avro) on queues and caches—never native unsafe deserialization (`pickle`/Java `ObjectInputStream`).
  - Re-verify authorization/business invariants when consuming asynchronous jobs (do not blindly trust stale permissions queued earlier).
- **Resilience & Poison-Pill Handling**:
  - Configure dead-letter queues (DLQs), max retry counts, message size limits, consumer idempotency, and TTL/eviction policies to prevent memory exhaustion or infinite retry loops.

## Deliverable Format

- **Cache & Queue Audit Table**: `System | Control Area | Finding | Impact | Config / Code Remediation`.
