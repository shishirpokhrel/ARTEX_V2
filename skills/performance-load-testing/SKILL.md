---
name: performance-load-testing
description: "Plan and analyze load, stress, soak, and spike tests: workload models, p95/p99 SLAs, and bottlenecks."
license: MIT
compatibility: ARTEX agents
---

# Performance & Load Testing QA

Design, execute, and analyze realistic performance tests (load, stress, spike, and soak/endurance) to verify SLAs before launch and pinpoint scalability bottlenecks accurately.

## Core Methodology

1. **Workload Modeling (Production-Realistic)**
   - Model realistic traffic mixes (read/write ratios, auth flows, payload sizes, think times, cache hit distribution, and data volume—never test against an empty database!).
   - Define explicit pass/fail thresholds: RPS/throughput, error rate (< 0.1%), p50/p95/p99 latency, and resource utilization ceilings.
2. **Test Types & Purpose**
   - **Baseline / Smoke**: Sanity-check scripts and measure single-user latency.
   - **Load Test**: Sustained expected peak traffic (1x–1.5x) to validate SLO compliance.
   - **Stress / Breakpoint Test**: Ramp progressively until error rate or latency breaks to find true capacity knee and failure mode.
   - **Spike Test**: Sudden burst (5x–10x) to verify autoscaling, queueing, rate limiting, and load shedding.
   - **Soak / Endurance Test**: Sustained moderate load over hours to uncover memory leaks, connection pool leaks, DB bloat, and log/disk growth.
3. **Avoid Measurement Pitfalls**
   - Avoid coordinated omission (use open-model arrival-rate generators like k6 `constant-arrival-rate` rather than closed virtual-user loops alone).
   - Ensure the load generator itself is not CPU/network/fd-saturated.
   - Isolate staging/perf environments and stub or rate-cap paid third-party APIs.
4. **Bottleneck Correlation**
   - Correlate client latency curves with server CPU, memory/GC, DB query plans, lock waits, connection pools, and upstream latencies.

## Deliverable Format

1. **Test Plan & SLO Thresholds** — Traffic mix, target RPS, dataset scale, and pass/fail gates.
2. **Results Summary** — `Scenario | RPS | Error % | p50 | p95 | p99 | Saturation Point | Pass/Fail`.
3. **Bottleneck Analysis & Tuning Plan** — Top limiting factors with ranked engineering fixes.
