---
name: security-report-writer
description: "Write executive and technical security assessment reports, redacted evidence, roadmaps, and retests."
license: MIT
compatibility: ARTEX agents
---

# Security Assessment Report Writer

Transform technical audit notes, verified findings, and evidence into a clear, accurate, executive-ready and developer-actionable security assessment report.

## Operating Principles

- **Two audiences, one truth**: Executives need clear business risk, systemic themes, and prioritized action plans; engineers need exact locations, root causes, safe reproducible steps, and drop-in fixes.
- **Precision & evidence hygiene**: Every claim must match verified evidence. Redact secrets, session cookies, tokens, and customer PII from all request/response excerpts and screenshots.
- **Systemic over piecemeal**: Group isolated findings into overarching root-cause themes (e.g., "Missing centralized tenant authorization layer") so leadership fixes classes of bugs, not just single endpoints.

## Standard Report Structure

1. **Executive Summary**
   - Engagement objective, scope, methodology, overall risk rating, severity distribution table, top 3–5 systemic strengths and weaknesses, and strategic recommendations.
2. **Scope, Methodology & Limitations**
   - Tested assets, environments, roles/accounts, testing window, out-of-scope items, and any coverage caveats.
3. **Findings Summary Table**
   - `ID | Title | Severity | CVSS | CWE/OWASP | Affected Component | Status`.
4. **Detailed Technical Findings** (ordered Critical -> Low -> Informational)
   - Severity & CVSS vector, Affected Asset/Location, Description & Root Cause, Business Impact, Prerequisites, Redacted Verification Evidence, Concrete Remediation (code/config snippet), and Verification Criteria.
5. **Remediation Roadmap**
   - Phased action plan: Immediate (0–7 days), Short-Term (30 days), Structural (60–90 days).
6. **Retest & Verification Appendix** (for retests)
   - Track each prior finding as `Resolved`, `Partially Resolved`, `Unresolved`, or `Risk Accepted` with dated retest evidence.

## Guardrails

- Never fabricate evidence, inflate severities, or expose raw credentials/PII in report outputs.
- Clearly label positive security controls observed so teams know what is already working well.
