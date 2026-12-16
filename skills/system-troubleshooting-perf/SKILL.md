---
name: system-troubleshooting-perf
description: "Diagnose OS and runtime bottlenecks: CPU, memory/OOM, disk I/O, sockets, ulimits, and systemd."
license: MIT
compatibility: ARTEX agents
---

# System Troubleshooting & Performance Diagnostics

Systematically diagnose production OS, container, and runtime degradation using the USE (Utilization, Saturation, Errors) method to isolate root causes rapidly without guesswork.

## Core Diagnostic Workflow

1. **Triage Blast Radius & Baseline**
   - Identify affected hosts/pods, start time, recent deploys/config changes, and whether impact is global, zonal, or single-instance.
2. **CPU & Scheduling Analysis**
   - Separate user CPU (app compute/GC/JSON/crypto), system CPU (syscalls/context switches/locks), I/O wait, steal time (noisy VM neighbor), and container CPU CFS throttling.
3. **Memory, Swap & OOM Investigation**
   - Check RSS vs. page cache vs. cgroup memory limits, OOM-killer events (`dmesg`), allocator fragmentation, GC pressure, and steady heap/goroutine/fd growth indicating leaks.
4. **Disk, Filesystem & I/O Saturation**
   - Check disk space (`df -h`), inode exhaustion (`df -i`), IOPS/latency queues, unlinked open files holding disk space, and sync/fsync stalls (WAL/log writes).
5. **Networking, Sockets & Limits**
   - Check file descriptor exhaustion (`ulimit -n`), ephemeral port / `TIME_WAIT` exhaustion, SYN backlog drops, DNS resolution latency/failures, MTU/PMTUD issues, and TLS handshake overhead.
6. **Service Lifecycle & Stability**
   - Inspect `systemd` journal / container exit codes (`137` OOMKill, `139` SIGSEGV, `143` SIGTERM), crash loops, and readiness probe failures.

## Deliverable Format

1. **Root Cause Summary** — Confirmed bottleneck with supporting metrics/logs.
2. **Evidence & USE Breakdown** — CPU, Memory, Disk, Network, and Limit observations.
3. **Immediate Mitigation & Permanent Fix** — Tuning parameters, code/resource fixes, and alerts to prevent recurrence.
