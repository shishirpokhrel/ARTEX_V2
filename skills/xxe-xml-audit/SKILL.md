---
name: xxe-xml-audit
description: "Audit XML parser settings, DTD/external entity disabling, and SOAP, SAML, Office, and SVG parsing."
license: MIT
compatibility: ARTEX agents
---

# XXE & XML Parser Security Audit

Assess all XML ingestion surfaces—SOAP, SAML, RSS/Atom, SVG, DOCX/XLSX/PPTX, PDF/XMP metadata, and config imports—to ensure parsers reject Document Type Definitions (DTDs) and external entity resolution.

## Core Review Areas

- **Parser Inventory**: Locate every XML, XSLT, XPath, and Office-document parsing library across backend services and background workers.
- **Strict Parser Hardening**:
  - Disallow DTDs completely (`disallow-doctype-decl = true`) wherever DTDs are not required.
  - Disable external general entities, external parameter entities, external DTD loading, and XInclude.
  - Disable network resolution in custom entity resolvers and XSLT stylesheets.
- **Entity Expansion DoS**: Confirm limits on entity expansion depth and document size to prevent quadratic/billion-laughs memory exhaustion.
- **Hidden XML Surfaces**: Check SVG uploads, Office document parsers, SAML assertions, Maven/build parsers, and third-party libraries that silently parse XML internally.

## Language Hardening Reference

- **Java**: `DocumentBuilderFactory` / `SAXParserFactory` / `XMLInputFactory` with `FEATURE_SECURE_PROCESSING`, `disallow-doctype-decl`, and `ACCESS_EXTERNAL_DTD`/`SCHEMA` set to `""`.
- **Python**: Replace stdlib `xml.etree` / `minidom` / `lxml` defaults with `defusedxml` or `resolve_entities=False, no_network=True`.
- **.NET**: `XmlReaderSettings { DtdProcessing = DtdProcessing.Prohibit, XmlResolver = null }`.
- **PHP**: Modern PHP 8+ disables external entity loading by default; verify `LIBXML_NOENT` and `LIBXML_DTDLOAD` flags are never passed.

## Deliverable Format

- **XML Parser Table**: `Location | Library | Surface | DTD/Entity Settings | Verdict | Fix`.
- **Verification**: Unit test asserting that an XML document with a DTD declaration is cleanly rejected.
