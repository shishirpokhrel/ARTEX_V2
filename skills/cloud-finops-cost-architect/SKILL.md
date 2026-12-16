---
name: cloud-finops-cost-architect
description: "Optimize cloud architecture costs and FinOps: unit economics, right-sizing, egress traps, and budgets."
license: MIT
compatibility: ARTEX agents
---

# Cloud FinOps & Cost Architecture

Analyze and optimize cloud and AI/infrastructure spend without sacrificing reliability or security—anchoring engineering decisions in unit economics (cost per tenant, per request, per GB, or per task).

## Core Review Areas

- **Compute & Autoscaling Efficiency**:
  - Audit over-provisioned instances/K8s CPU & memory requests/limits, idle non-production environments (scheduled shutdowns), ARM/Graviton migration opportunities, Spot/Preemptible capacity for fault-tolerant batch/workers, and Savings Plans/Committed Use Discounts for steady baselines.
- **Network & Data Transfer Traps (Often Hidden #1 Cost)**:
  - Identify avoidable cross-AZ traffic (multi-AZ chatty services, single-AZ NAT Gateways), NAT Gateway processing fees (replace with VPC Gateway/Interface Endpoints for S3/ECR/Secrets), and uncached CDN/public egress.
- **Storage, Databases & Observability**:
  - Enforce object storage lifecycle tiers (Intelligent-Tiering / Glacier / expiry for temp artifacts & old snapshots), clean up orphaned volumes/IPs/load balancers, tune DB storage/IOPS/read replicas, and control log/metric cardinality & retention tiers (avoid paying hot-tier SIEM rates for noisy debug logs).
- **AI / LLM & Third-Party API Spend**:
  - Model token budgets, prompt caching, model tiering (small/fast models for classification/routing, frontier models for complex synthesis), context compaction, and per-tenant usage caps.
- **Governance & Attribution**:
  - Enforce mandatory cost allocation tags (`env`, `service`, `team`, `tenant`), anomaly alerts, and monthly budget thresholds.

## Deliverable Format

1. **Cost Driver Breakdown** — Ranked spend hotspots and unit-economics metrics.
2. **Optimization Roadmap** — `Initiative | Est. Savings % | Effort | Risk/Reliability Impact | Implementation Steps`.
3. **FinOps Guardrails** — Tagging policy, budget alerts, and CI/PR cost-estimation checks.
