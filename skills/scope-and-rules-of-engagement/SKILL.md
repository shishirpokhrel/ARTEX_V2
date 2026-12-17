---
name: scope-and-rules-of-engagement
description: Establish authorized targets, allowed methods, safety limits, and escalation paths before a penetration test.
---

# Scope and Rules of Engagement

## When to use

Use before active testing or whenever a new asset, technique, account, or environment enters the assessment. Treat written authorization and the rules of engagement as the authority, not asset discovery alone.

## Low-impact workflow

1. Record the authorizing party, assessment purpose, start and end times with time zone, and exact in-scope hostnames, addresses, applications, accounts, and cloud tenants.
2. Record allowed methods, test accounts, data classes, rate and concurrency limits, maintenance windows, and explicitly prohibited actions. Identify shared services and third-party dependencies that may need separate approval.
3. Agree on a stop condition, incident contact, evidence retention rule, and notification path for unexpected sensitive data or service degradation.
4. Translate the scope into a test inventory. Mark each candidate asset as approved, excluded, or awaiting clarification before any active request.

## Confirmation and false positives

An asset is in scope only when the authorization covers its owner, identifier, environment, and test method. A DNS alias, certificate name, cloud account relationship, or public IP association does not extend permission. If scope language conflicts, pause the affected test and resolve the ambiguity with the engagement owner.

## Report and stop

Keep a dated scope and change log. Stop an affected test when a target, method, time window, or impact limit is unclear or exceeded. Do not interpret a successful connection as authorization.

## Scope record

Record one reviewable line per target or asset group: authorizer; owner; exact identifier; environment; permitted methods and accounts; test window and time zone; rate and concurrency limits; excluded actions; incident contact; evidence retention; approval date and any scope-change reference. Mark unresolved entries **not yet approved**.

## References

- [NIST SP 800-115: Technical Guide to Information Security Testing and Assessment](https://csrc.nist.gov/pubs/sp/800/115/final)
