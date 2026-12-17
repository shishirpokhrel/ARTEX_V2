---
name: third-party-javascript
description: "Review third-party browser scripts and their access to sensitive application data."
---

# Review Third-Party JavaScript

## When to use

Use when an in-scope web application loads analytics, tag managers, widgets, payment helpers, or other scripts from external providers. This is a dependency and browser trust review; do not modify a provider's code or traffic.

## Low-impact workflow

1. Inventory script URLs, loaders, tag-manager rules, integrity attributes, CSP sources, and owners from the deployed page and configuration.
2. Classify each script by purpose and the page data it can access. Use a dedicated test account and seeded data to inspect network destinations without sending real personal information.
3. Compare production dependencies with approved vendor inventory, pinned versions, and update process. Check whether Subresource Integrity or an equivalent integrity control is feasible for static scripts.
4. Review whether consent, environment separation, and provider failure behavior match the intended policy.

## Confirmation and false positives

Confirm a finding when an unapproved script executes in a sensitive page, a script reaches test data outside its intended purpose, or a documented integrity boundary is absent in a way that permits unauthorized code changes. A third-party script or missing SRI attribute alone is not enough; dynamic scripts may require different controls.

## Report and stop

Report the script, owner, loaded version or URL, accessible data category, policy gap, and a redacted request or configuration excerpt. Do not capture production customer data or interfere with third-party services.

## References

- [OWASP Third Party JavaScript Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Third_Party_Javascript_Management_Cheat_Sheet.html)
