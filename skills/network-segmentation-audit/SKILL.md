---
name: network-segmentation-audit
description: "Audit VPC/subnet zoning, firewall rules, zero-trust boundaries, admin access, and egress controls."
license: MIT
compatibility: ARTEX agents
---

# Network Segmentation & Perimeter Audit

Evaluate network topology, firewall policies, private service boundaries, and egress controls to minimize lateral movement and exposed attack surface.

## Core Review Areas

- **Tier & Zone Isolation**:
  - Separate public edge (load balancers/WAF/CDN), application compute (private subnets), data tier (isolated DB/cache subnets), and management plane.
  - Ensure production, staging, and development environments have zero shared flat networks or peering routes.
- **Ingress & Management Plane**:
  - Flag publicly exposed databases (5432, 3306, 6379, 27017, 9200), message brokers, admin UIs, metrics endpoints (`/metrics`, Prometheus, Grafana), and SSH/RDP (`0.0.0.0/0`).
  - Require private VPN/Zero-Trust proxy/Bastion/SSM with MFA for all administrative access.
- **East-West & Zero-Trust Controls**:
  - Verify default-deny between unrelated microservices (Security Groups, Kubernetes NetworkPolicies, or mTLS service-mesh authorization policies).
  - Never rely solely on source IP inside shared clusters or multi-tenant VPCs; pair network rules with cryptographic workload identity.
- **Egress Filtering**:
  - Restrict outbound internet egress from data and sensitive compute tiers to explicit allowlisted domains/endpoints (reduces SSRF, supply-chain callback, and data-exfiltration risk).

## Deliverable Format

- **Segmentation Matrix**: `Source Zone | Destination Zone | Allowed Ports/Protocols | Finding | Hardening Rule`.
