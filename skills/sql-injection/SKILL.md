---
name: sql-injection
description: Verify SQL Injection in authorized endpoints using bounded, low-impact tests of query semantics.
---

# Verify SQL Injection

## When to use

Use when an in-scope parameter may reach a database query, including a value, sort key, or filter expression. Limit tests to approved endpoints and test data.

## Verification workflow

1. Record a normal request, the parameter and response, and the expected query behavior. Identify whether input enters as a value or as an identifier such as a column name or sort key.
2. Change one input at a time. Prefer read-only true/false paired conditions or a small error probe. Repeat a few controlled comparisons using stable response fields; avoid long delay probes.
3. If source code or query logs are available under the assessment scope, check whether user input changes SQL structure, whether values use parameter binding, and whether dynamic identifiers use allowlists.
4. Once a reliable query-semantic difference appears, confirm it against minimal test data. Do not enumerate tables, export records, or attempt writes.

## Confirmation and false positives

Confirm when controlled input reproducibly changes database query semantics or returns controlled test data outside the intended filter. A single HTTP 500, generic error, or response-length change is insufficient. Rule out dynamic page content, cache effects, WAF responses, input validation, request order, and network jitter. Timing observations require baseline and repeated controls.

## Report and stop

Report the input point, query context, minimal paired requests, stable difference, repeat count, and evidence. Redact database names, real records, and credentials. Stop after reliable confirmation; do not proceed to data extraction, privilege changes, or file operations.

## References

- [OWASP WSTG v4.2: Testing for SQL Injection](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/07-Input_Validation_Testing/05-Testing_for_SQL_Injection/)
