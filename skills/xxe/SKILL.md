---
name: xxe
description: Verify XXE (XML External Entity) parsing weaknesses through controlled, low-impact tests in an authorized assessment.
---

# Verify XXE

## When to use

Use when an in-scope service consumes XML, SOAP, SAML, SVG, Office documents, or another XML-based format. Prefer a controlled marker file or an owned callback host. Do not read system files or sensitive configuration.

## Verification workflow

1. Capture a valid XML input and its result. Identify whether parsing occurs in the browser, gateway, application, file processor, or background job.
2. Use a small harmless document to test, one feature at a time, whether the parser accepts DTDs, resolves external entities, or fetches network resources. Assign a unique marker to each callback.
3. If the workflow uses XInclude or XSLT, inspect those stages separately; rejecting a DTD does not establish that every XML processing stage blocks external access.
4. Where relevant, compare the same input through API and upload paths. Keep document size and request count bounded; avoid entity expansion tests that consume resources.

## Confirmation and false positives

Confirm with a response containing an owned marker or a server-origin callback matching the unique marker and test time. Accepting `DOCTYPE`, echoing the entity text, a parser error, or a browser-origin request is insufficient. Check callback source and path, and rule out prefetching, caching, and client-side parsing.

## Report and stop

Report the entry point, parsing stage, minimum XML change, response or callback evidence, and affected processing paths. Recommend disabling unnecessary DTD and external entity resolution and restricting parser network access. Stop after demonstrating external resource access; do not pivot to internal hosts, cloud metadata, or sensitive files.

## References

- [OWASP XML External Entity Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/XML_External_Entity_Prevention_Cheat_Sheet.html)
