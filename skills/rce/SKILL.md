---
name: rce
description: "Verify RCE (Remote Code Execution) in an authorized scope with minimal, nonpersistent evidence."
---

# Verify RCE

## When to use

Use this skill when untrusted input may reach a server-side command call, template engine, deserializer, file converter, or plugin. Prefer an isolated test environment and code or log evidence. Do not confuse reflected text with server-side execution.

## Low-impact workflow

1. Confirm the input point, target environment, allowed proof method, and stop condition. Establish ordinary-input response and log baselines.
2. In an explicitly authorized test environment, use one unique, side-effect-free marker and observe deterministic server-side output or a callback to an approved observer. For blind behavior, correlate the marker with request ID, time, and source. Do not read system files or credentials or write persistent files.
3. Compare a nonexecuting control input. Use server logs or the execution path when available to establish that the target process, rather than a client or intermediary, produced the marker. If production cannot support safe proof, report the issue as suspected and reproduce in isolation.

## Confirmation and false positives

Confirm when the unique marker ties the request to a server-side execution event and its result. Rule out reflection, client-side evaluation, expected application commands, network jitter, intermediary callbacks, and safe template expression evaluation. A single timing difference or echoed string is insufficient.

## Report and stop

Report the entry point, test environment, minimal request, control result, server-side evidence, privilege boundary, and confidence. Stop at first confirmation. Do not attempt reverse connections, persistence, lateral access, or broader command capability.

## References

- [OWASP WSTG v4.2: Testing for Code Injection](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/07-Input_Validation_Testing/11-Testing_for_Code_Injection/)
