---
name: network-architecture-design
description: "Design enterprise and cloud networks: VPC/CIDR/IPAM, routing, L4/L7 load balancing, VPN, and HA."
license: MIT
compatibility: ARTEX agents
---

# Network Architecture & Design

Design resilient, secure, scalable enterprise and cloud network topologies with clean IP addressing, multi-AZ fault isolation, zero-trust connectivity, and predictable routing.

## Core Design Areas

- **IP Addressing & IPAM**:
  - Plan non-overlapping RFC1918 CIDRs across regions, accounts, environments (prod/staging/dev), and on-prem sites; reserve headroom for Kubernetes pods/services and future peering/M&A.
- **Subnetting & Routing Topology**:
  - Separate public edge, private application, isolated data, and transit subnets across >= 2–3 Availability Zones.
  - Design hub-and-spoke / Transit Gateway / Cloud Router architectures with explicit route tables, NAT Gateway HA (per-AZ to avoid cross-AZ outage & data charges), and PrivateLink/VPC endpoints for cloud services.
- **Load Balancing & Edge Traffic**:
  - Select L4 (NLB/TCP/UDP passthrough) vs. L7 (ALB/Envoy/Nginx HTTP/gRPC routing) intentionally; configure health checks, connection draining, TLS termination/re-encryption, and dual-stack IPv6 readiness.
- **Hybrid & Zero-Trust Remote Access**:
  - Prefer Zero-Trust Network Access (ZTNA / Identity-Aware Proxy / WireGuard/Tailscale/SSM) with device/MFA checks over flat corporate VPNs; use redundant IPSec/Direct Connect/Interconnect links with BGP failover for hybrid sites.
- **Observability & Diagnostics**:
  - Plan VPC Flow Logs, DNS query logging, BGP/tunnel health alerts, and clean troubleshooting paths (DNS, routing, firewall, TLS, MTU).

## Deliverable Format

1. **Topology Diagram** — Mermaid/ASCII network diagram with CIDRs, AZs, gateways, and trust zones.
2. **IPAM & Routing Table** — Subnets, routes, NAT/egress, and peering boundaries.
3. **HA, Security & Cost Trade-Offs** — Single points of failure, cross-AZ transfer costs, and failover verification.
