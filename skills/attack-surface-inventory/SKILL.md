---
name: attack-surface-inventory
description: "Catalog external and internal assets, endpoints, tech stacks, shadow services, and scope boundaries."
license: MIT
compatibility: ARTEX agents
---

# Attack Surface Inventory & Mapping

Build an accurate, structured inventory of in-scope assets, services, APIs, authentication boundaries, and technology stacks to drive focused security assessments and eliminate blind spots.

## Core Workflow

1. **Scope Verification First**
   - Confirm exact authorized domains, IP ranges, environments (staging/prod), cloud accounts, and excluded systems before cataloging.
2. **Asset & Service Cataloging**
   - Organize discovered assets hierarchically: Organization -> Domains/Subdomains -> Hosts/IPs -> Services/Ports -> Web Apps & APIs -> Data Stores.
   - Identify technology stacks (frameworks, gateways, CDNs, auth providers, databases, third-party SaaS integrations).
3. **Entry-Point & Auth Classification**
   - Tag every web route and API endpoint by exposure (`Public`, `Authenticated`, `Partner`, `Admin/Internal`), HTTP methods, input types (JSON, multipart, GraphQL, WebSocket), and data sensitivity.
4. **Shadow & Drift Detection**
   - Flag undocumented endpoints, forgotten staging/RC environments, legacy API versions, exposed developer portals/docs, and third-party widgets.
5. **Assessment Prioritization**
   - Rank surfaces by exposure x privilege sensitivity x complexity (e.g., auth/SSO, financial/admin APIs, file processors, webhooks, multi-tenant endpoints first).

## Deliverable Format

- **Asset Register**: `Asset | Type | Environment | Tech Stack | Auth Boundary | Owner | Priority`.
- **High-Value Audit Targets**: Top 5–10 surfaces recommended for deep review and why.
