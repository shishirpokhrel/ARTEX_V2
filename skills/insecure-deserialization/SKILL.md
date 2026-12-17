---
name: insecure-deserialization
description: Assess untrusted deserialization through code, configuration, and harmless type-validation evidence.
---

# Verify insecure deserialization

## When to use

Use when cookies, queues, files, RPC messages, or API bodies can reach a native object deserializer. A serialized-looking value is only a lead; identify the actual parser, trust boundary, and allowed object types.

## Low-impact workflow

1. Map the data producer, transport, and deserialization call from source, dependency inventory, or owner-provided traces. Record whether untrusted users can supply or alter the bytes.
2. Read serializer settings, type allowlists, signing or integrity controls, and the runtime library version. Check whether the effective configuration matches the deployed build.
3. If an isolated test is available, submit a harmless unsupported type or malformed envelope once and confirm it is rejected before object construction. Use only data owned by the assessment team.
4. Trace any reachable dangerous type resolution or callback in code. Do not infer RCE from a version or format fingerprint alone.

## Confirmation and false positives

Confirm the unsafe boundary when untrusted data can select or construct classes outside an enforced allowlist, or when a demonstrated validation gap reaches the deserializer. A parser error, base64 value, or signed token without a bypass is not sufficient. Separate exposure from any proven impact.

## Report and stop

Report the entry point, parser/library, integrity and type restrictions, reachable code path, test result, and confidence. Do not use gadget chains, command execution payloads, or resource-exhaustion objects.

## References

- [OWASP Deserialization Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Deserialization_Cheat_Sheet.html)
