---
name: attack-surface-inventory
description: Build an authorized, evidence-backed inventory of externally and internally reachable assessment assets.
---

# Attack Surface Inventory

## When to use

Use at the beginning of an assessment and after material deployment changes. The goal is to find testable assets and their owners without expanding beyond the agreed scope.

## Low-impact workflow

1. Start with the approved asset list, architecture diagrams, cloud inventory exports, DNS records, certificate inventory, and application/API catalogs supplied by the owner.
2. Use passive records and approved management views to map hostnames, addresses, environments, exposed services, software owners, and data sensitivity. Record the observation time and source.
3. Reconcile aliases, load balancers, CDN endpoints, shared IPs, and decommissioned assets with the owner. Label uncertain ownership and avoid active probing of those candidates.
4. Prioritize approved assets by reachability, privilege boundary, data sensitivity, and change frequency; hand the resulting inventory to test planning.

## Confirmation and false positives

Confirm an asset only with an owner-approved identifier or management record. Historical DNS, a certificate transparency entry, or a scanner banner can refer to another tenant or an obsolete deployment. Distinguish discovery from authorization and current exposure.

## Report and stop

Deliver an inventory with identifiers, owner, environment, evidence source, confidence, and scope status. Stop discovery at an ownership or authorization boundary; do not enumerate third-party tenants or scan adjacent address space.

## References

- [NIST SP 800-115: Discovery and assessment planning](https://csrc.nist.gov/pubs/sp/800/115/final)
- [OWASP WSTG v4.2: Information Gathering](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/01-Information_Gathering/)
