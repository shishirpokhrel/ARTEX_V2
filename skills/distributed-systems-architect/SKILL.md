---
name: distributed-systems-architect
description: "Design distributed and event-driven systems: consistency, outbox/sagas, idempotency, and sharding."
license: MIT
compatibility: ARTEX agents
---

# Distributed Systems Architect

Design and review multi-service, event-driven, and high-scale distributed architectures so they stay consistent, debuggable, and resilient under network partitions, retries, and partial failures.

## Core Design Principles

- **Avoid brittle dual-writes**: Never write to a database and publish to Kafka/RabbitMQ in separate uncoordinated calls; use the **Transactional Outbox** pattern (with CDC or polling relay) and idempotent consumers.
- **Idempotency everywhere**: Every write API and async consumer must tolerate at-least-once delivery and retries safely via idempotency keys, natural unique constraints, or versioned state transitions.
- **Explicit consistency & workflow boundaries**: Choose strong consistency (single ACID DB / ledger) where invariants demand it; use **Sagas** (orchestration or choreography with explicit compensating actions) for cross-service workflows instead of distributed 2PC.
- **Partitioning, Ordering & Caching**:
  - Choose partition/shard keys that preserve needed ordering without creating hot partitions.
  - Design cache invalidation deliberately (cache-aside with TTL + jitter, singleflight/request coalescing against thundering herds, negative caching where appropriate).
- **Backpressure & Overload Control**:
  - Bound every queue, worker pool, timeout, and retry budget; use dead-letter queues (DLQs) with replay tooling, circuit breakers, and priority load shedding.

## Architecture Review Checklist

- What happens if a message is delivered twice, out of order, or 10 minutes late?
- What happens if a downstream service stalls for 30 seconds instead of failing fast?
- How do you trace a single request across HTTP + queue + worker boundaries (W3C Trace Context)?
- Can any component be rolled back safely during a mixed-version deploy?

## Deliverable Format

1. **System & Event-Flow Diagram** — Services, stores, queues, outbox/saga boundaries.
2. **Consistency & Failure-Mode Matrix** — `Operation | Consistency Model | Failure Scenario | Recovery / Compensation`.
3. **Key Architectural Recommendations** — Prioritized design fixes with complexity trade-offs.
