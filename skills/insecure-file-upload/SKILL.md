---
name: insecure-file-upload
description: "Verify Insecure File Upload in an authorized scope across storage, processing, and access boundaries."
---

# Verify Insecure File Upload

## When to use

Use this skill when an upload may become executable content, active browser content, or a file accessible beyond its intended audience. Follow the receive, store, transform, and serve path. Upload acceptance alone is not a vulnerability.

## Low-impact workflow

1. Confirm permitted file types, size, and test location. Upload a harmless file with a unique non-sensitive marker. Record its name, declared type, upload response, storage reference, and processing result.
2. With another approved test account, check the intended access boundary. Compare downloaded bytes and final Content-Type, Content-Disposition, and X-Content-Type-Options headers. To check type validation, use non-executable files and vary one declared extension or type at a time.
3. Suspected active rendering or server-side execution should be tested only in isolation with an approved, side-effect-free marker. Do not upload web shells, collect cookies, or overwrite configuration files.

## Confirmation and false positives

Confirm when an unauthorized party can access a private test file, or when the test file is actually processed, executed, or rendered outside the intended restriction. Keep the upload and final access requests, response headers, before/after content, and ownership evidence. Rule out successful upload followed by sanitization, conversion, attachment-only download, enforced access control, or an unreachable stored object. A mismatched extension or MIME type without boundary impact is only a validation observation.

## Report and stop

Report the upload entry point, file type, processing chain, expected and actual behavior, minimal redacted evidence, and risk category. Stop after one valid proof or on encountering real user files or execution capability.

## References

- [OWASP File Upload Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)
