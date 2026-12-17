---
name: api-property-authorization
description: "Verify API response-property authorization across owned test roles."
---

# Verify API Property Authorization

## When to use

Use when an API returns objects with fields that have different visibility rules, such as private profile attributes, internal flags, or tenant metadata. This skill focuses on property-level read authorization; use IDOR/BOLA for whole-object access and mass assignment for unauthorized writes.

## Low-impact workflow

1. Obtain the approved schema or response contract and label which fields each test role may read. Seed one object with harmless distinguishable values.
2. Request the same test-owned object as its owner and one lower-privilege test account. Compare field names and values, including nested objects, alternate representations, and documented API versions.
3. Check that selection options, sparse fieldsets, or serializer choices do not expose a restricted field. Make only the minimum normal requests needed for the identified field.
4. Correlate the response with server-side field policy or schema documentation before classifying a field as sensitive.

## Confirmation and false positives

Confirm when an unauthorized test role receives a field it should not read. A field name with a null value, a public field, or a value already available to that role is insufficient. Distinguish field-level disclosure from access to the entire wrong object, and rule out cached owner responses.

## Report and stop

Report the endpoint, field, expected role policy, two test identities, and minimal redacted response difference. Stop after one proof. Do not enumerate real users or collect unrelated properties.

## References

- [OWASP API3:2023 Broken Object Property Level Authorization](https://api-security.owasp.org/editions/2023/en/0xa3-broken-object-property-level-authorization/)
