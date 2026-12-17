---
name: api-inventory-version-drift
description: "Find undocumented or deprecated API versions through authorized inventory comparison."
---

# Review API Inventory and Version Drift

## When to use

Use when an organization has multiple API versions, gateways, environments, or teams and may have undocumented, abandoned, or shadow endpoints. This is a scoped inventory review rather than blind endpoint brute forcing.

## Low-impact workflow

1. Collect the approved API catalog, OpenAPI/GraphQL schemas, gateway routes, deployment manifests, and owner list for the assessment scope.
2. Compare those sources with passive gateway logs and normal client traffic to find routes or versions with no owner, documentation, or deprecation status. Do not enumerate arbitrary paths.
3. For one candidate, use a normal read-only method approved by the owner to confirm that the deployed route exists and identify its version and authentication policy. Compare it with the current supported route.
4. Record whether the candidate is reachable from the intended network and whether it still receives security updates and monitoring.

## Confirmation and false positives

Confirm an inventory gap when a reachable deployed API lacks an accountable owner or approved lifecycle entry. An old URL that returns a gateway 404, a documented compatibility alias, or an internal-only route outside the agreed scope is not automatically a vulnerability. Security impact requires a concrete weaker control or unsupported version.

## Report and stop

Report the route, deployment and owner evidence, version status, exposure, and any specific control difference. Stop after identifying the lifecycle gap; do not fuzz undocumented endpoints or access production records.

## References

- [OWASP API9:2023 Improper Inventory Management](https://api-security.owasp.org/editions/2023/en/0xa9-improper-inventory-management/)
