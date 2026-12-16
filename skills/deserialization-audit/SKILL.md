---
name: deserialization-audit
description: "Audit unsafe deserialization across Java, Python, PHP, .NET, YAML, and session/cache formats."
license: MIT
compatibility: ARTEX agents
---

# Deserialization Security Audit

Identify and eliminate insecure deserialization of untrusted data across API payloads, cookies, caches, message queues, and inter-service RPCs.

## Core Review Areas

- **Data-Only Formats First**: Prefer strict JSON/Protobuf/MsgPack mapped to explicit typed DTOs rather than native object serialization.
- **Language-Specific High-Risk APIs**:
  - **Java**: `ObjectInputStream`, Jackson `enableDefaultTyping` / `activateDefaultTyping`, SnakeYAML `new Yaml()` without `SafeConstructor`, XStream without allowlist, JNDI lookups on untrusted data.
  - **Python**: `pickle.loads`, `marshal`, `shelve`, `yaml.load` (must use `yaml.safe_load`), `jsonpickle`.
  - **PHP**: `unserialize()` on untrusted input (use `json_decode` or `allowed_classes => false`), `phar://` stream wrapper exposure in file operations.
  - **.NET**: `BinaryFormatter`, `SoapFormatter`, `NetDataContractSerializer`, `LosFormatter`, `TypeNameHandling` != `None` in Newtonsoft.Json.
  - **Ruby / Node**: `Marshal.load`, `YAML.load` (use `YAML.safe_load`), `node-serialize`.
- **Trust Boundaries**: Check not only HTTP bodies, but also cookies, signed-vs-unsigned session stores, Redis/Memcached entries, and Kafka/RabbitMQ messages.
- **Integrity Controls**: If native serialization is unavoidable in legacy systems, require cryptographic authenticity (HMAC/AEAD) *before* deserialization plus strict class allowlists (e.g., Java `ObjectInputFilter`).

## Deliverable Format

- **Deserialization Inventory**: `Location | Format/API | Data Source | Integrity Check | Risk | Safe Alternative`.
- **Migration Plan**: Drop-in safe parser replacements and linter/SAST rules to block reintroduction.
