---
name: prototype-pollution
description: Check attacker-controlled JavaScript object keys with isolated markers and code-path evidence.
---

# Verify prototype pollution

## When to use

Use when untrusted nested keys flow into JavaScript merge, clone, or path-assignment code. Check client-side and server-side paths separately; an unexpected property on one object is not automatically prototype pollution.

## Low-impact workflow

1. Review input parsing and merge code or dependency behavior. Identify the exact key path, target object, and whether the runtime rejects prototype-changing keys.
2. For a client-side path, use a disposable browser profile and an owned test page. Set a unique, nonfunctional marker once, then inspect whether a newly created empty object inherits it; close the profile after collecting evidence.
3. For a server-side path, prefer code review or an isolated process. Do not inject prototype keys into a shared production worker, where state may affect other users.
4. Trace a specific application read of the inherited property before assigning security impact. Record whether a schema, own-property check, or null-prototype map prevents the path.

## Confirmation and false positives

Confirm pollution when the marker is inherited through the base prototype by a fresh object and is attributable to the controlled input. An own property or simple reflection is insufficient. Report an unproven downstream gadget separately as a potential impact, not a demonstrated exploit.

## Report and stop

Record source, merge operation, target prototype, unique marker, scope of persistence, and any proven sensitive sink. Do not set common application keys, alter shared server state, or attempt privilege changes.

## References

- [OWASP Prototype Pollution Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Prototype_Pollution_Prevention_Cheat_Sheet.html)
- [OWASP WSTG: Prototype Pollution](https://wstg.owasp.org/latest/4-Web_Application_Security_Testing/07-Injection/22-Prototype_Pollution/)
