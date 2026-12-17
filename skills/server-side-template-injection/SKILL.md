---
name: server-side-template-injection
description: Verify server-side template evaluation with inert evidence in an authorized test environment.
---

# Verify server-side template injection

## When to use

Use when user-controlled text may become template source rather than a value passed to a server-side template. This is distinct from reflected XSS and from the general RCE skill: establish the template boundary before considering execution impact.

## Low-impact workflow

1. Identify the rendering path from source, configuration, or owner-provided architecture. Use a test account and a disposable page or template; capture how an ordinary unique marker renders.
2. In an isolated test environment, submit one inert arithmetic or formatting expression supported by the identified engine, plus a literal control. Avoid engine discovery fuzzing on a shared production service.
3. Compare rendered output and server logs. Check whether the server evaluated the expression, whether escaping occurred, and whether the same text could have been transformed by client-side code or a preview service.
4. If the production path cannot be reproduced safely, retain code and configuration evidence and classify the result as suspected rather than forcing a live exploit.

## Confirmation and false positives

Confirm template injection only when controlled input is evaluated as template syntax on the server across a matching control. Reflection, a template error, or client-side rendering alone is insufficient. An inert expression proves evaluation, not arbitrary command execution; assess any stronger impact by code review or a separately authorized lab.

## Report and stop

Record the input point, template engine and version, control and evaluated result, server-side evidence, and trust boundary. Stop before reading files, invoking commands, or using network callbacks.

## References

- [OWASP WSTG v4.2: Testing for Server-side Template Injection](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/07-Input_Validation_Testing/18-Testing_for_Server-side_Template_Injection/)
