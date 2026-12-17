---
name: path-traversal-lfi-rfi
description: Verify path traversal, local file inclusion, and remote file inclusion in authorized file-handling features with controlled evidence.
---

# Verify Path Traversal / LFI / RFI

## When to use

Use when a request can influence a file path, template name, download key, archive entry, or include target. Identify the intended base directory and whether the operation reads, writes, or executes content. Test only paths and files covered by the assessment authorization.

## Low-impact workflow

1. Capture a valid request and an invalid-path control. Determine where decoding, path normalization, and file access occur from observable behavior or approved logs.
2. Prefer a harmless marker file placed just outside the allowed directory in an approved test environment. Change only the path parameter, then compare the returned bytes or file operation with the control.
3. If a marker cannot be prepared, use a preapproved, nonsensitive system file solely to establish unintended read access. Do not search for secrets or copy configuration files.
4. For LFI or RFI, distinguish inclusion from plain download. Test execution only with a harmless, approved test fixture and explicit scope for that operation. Do not deploy a shell or load an untrusted remote script.

## Confirmation and false positives

Confirm when the application actually reads or includes content outside the intended boundary, or writes to an unintended approved test path. Preserve the minimal request, expected boundary, actual content marker or approved log, and the normalized path when available. A 200 response, a reflected path, or a generic error is insufficient. Rule out public files, intended aliases, error-page bodies, cache responses, and a path that the server normalized back inside the allowed directory.

## Report and stop

Report the input point, intended file boundary, minimal before/after requests, exact observed effect, and impact limited to what was proven. Stop after one reliable proof or when further testing would access real secrets, modify production files, or execute code.

## References

- [OWASP WSTG v4.2: Directory Traversal and File Include](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/05-Authorization_Testing/01-Testing_Directory_Traversal_File_Include/)
