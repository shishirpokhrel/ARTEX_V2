---
name: injection-defense-audit
description: "Audit code and queries for SQL, NoSQL, OS command, LDAP, and template injection defenses."
license: MIT
compatibility: ARTEX agents
---

# Injection Defense Audit

Systematically review untrusted data flows into interpreters—databases, shells, template engines, directory services, and expression evaluators—and verify structural separation of code and data.

## Core Review Areas

- **SQL / ORM Queries**: Flag string concatenation, format strings, raw SQL helpers, and dynamic `ORDER BY` / column / table identifiers. Require bound parameters for values and strict allowlists for identifiers.
- **NoSQL Queries**: Check MongoDB/Elasticsearch/Redis query construction for unvalidated object/operator injection (e.g., nested JSON objects accepted where scalar strings are expected).
- **OS Command Execution**: Avoid invoking shells (`sh -c`, `cmd /c`, `shell=True`). Require native language libraries or direct argument-array execution (`exec.Command` / `subprocess.run([...], shell=False)`) with strict argument allowlists and `--` option terminators.
- **Template Engines (SSTI)**: Verify user input is passed strictly as template data/variables, never concatenated into template source strings; confirm sandboxed/auto-escaping configuration.
- **LDAP / XPath / Expression Languages**: Check for unescaped filter syntax or dynamic evaluation (`eval`, SpEL, OGNL, JEXL) on user-controlled inputs.

## Audit Workflow

1. Trace user-controlled sources (query params, path segments, JSON fields, headers, file names, DB-stored third-party data) to interpreter sinks.
2. Classify each sink by input type, validation/allowlist presence, and parameterization guarantee.
3. Recommend structural fixes (parameterized APIs, typed schemas, allowlist enums) plus static analysis rules (Semgrep/linter) to prevent regressions.

## Deliverable Format

- **Sink Inventory Table**: `File:Line | Interpreter | Input Source | Current Protection | Risk | Fix`.
- **Code Remediation**: Safe parameterized replacement and unit test case proving metacharacters are treated as literal data.
