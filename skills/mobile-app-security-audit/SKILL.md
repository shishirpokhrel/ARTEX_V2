---
name: mobile-app-security-audit
description: "Audit iOS/Android mobile apps against OWASP MASVS: local storage, TLS/ATS, deep links, and API auth."
license: MIT
compatibility: ARTEX agents
---

# Mobile Application Security Audit (OWASP MASVS)

Assess iOS, Android, React Native, and Flutter applications against OWASP MASVS / MASTG controls across local storage, transport, platform IPC, authentication, and backend API trust.

## Core Review Areas

- **Local Data Storage & Privacy**:
  - Verify sensitive tokens/keys live in iOS Keychain (proper `kSecAttrAccessible` class) or Android Keystore / EncryptedSharedPreferences—never plaintext SharedPreferences, SQLite, UserDefaults, logs, or external storage.
  - Check backup flags (`android:allowBackup="false"` or strict backup rules), keyboard cache/clipboard sensitivity, and screenshot/app-switcher masking on sensitive screens.
- **Network & Transport Security**:
  - Enforce HTTPS exclusively (iOS ATS enabled without broad exceptions; Android `network_security_config.xml` with `cleartextTrafficPermitted="false"`).
  - Verify TLS certificate validation is never disabled in release builds; assess certificate pinning + safe rotation strategy for high-risk financial/enterprise apps.
- **Platform Interaction & IPC**:
  - Audit Android exported components (`Activity`, `Service`, `BroadcastReceiver`, `ContentProvider` with `android:exported="true"`) for permission checks and intent validation.
  - Audit Universal Links / App Links / custom URL schemes (`myapp://`) for unvalidated deep-link parameters, open redirects, or sensitive state transitions.
  - Audit WebViews: disable JavaScript/file access (`setAllowFileAccess(false)`) unless needed, restrict loaded origins, and harden JS bridges (`@JavascriptInterface`).
- **Client Trust & Build Hygiene**:
  - Never embed privileged backend secrets in client binaries; enforce all authorization, pricing, and integrity checks server-side.
  - Verify release builds disable debuggable flags, strip verbose logs, and use proper code signing.

## Deliverable Format

- **MASVS Compliance Table**: `MASVS Category | Platform | Component | Finding | Severity | Remediation`.
