---
name: llm-ai-security-audit
description: "Audit AI/LLM apps against OWASP LLM Top 10: prompt injection, tool sandboxing, RAG, and data leaks."
license: MIT
compatibility: ARTEX agents
---

# AI & LLM Application Security Audit

Review LLM-powered applications, agents, RAG pipelines, and MCP/tool integrations against the OWASP Top 10 for LLM Applications.

## Core Review Areas

- **Prompt Injection & Untrusted Data Separation**:
  - Identify all untrusted content entering model context (user inputs, retrieved documents, web pages, emails, DB rows, tool outputs).
  - Assume prompt-level instructions alone cannot provide a hard security boundary; enforce authorization, input validation, and action limits deterministically in code outside the model.
- **Excessive Agency & Tool/MCP Sandboxing**:
  - Enforce least-privilege tool schemas and per-user authorization on every tool call (never execute tools under a global admin credential on behalf of a low-privilege user).
  - Require human-in-the-loop approval gates for irreversible, destructive, financial, or external-communication actions.
  - Isolate code/shell execution tools inside hardened sandboxes with strict filesystem, network egress, CPU, and time limits.
- **Insecure Output Handling**:
  - Treat LLM outputs as untrusted data: sanitize/encode before rendering in HTML/Markdown (XSS), never pass raw LLM output directly to SQL, shell, or `eval`.
- **RAG, Privacy & Multi-Tenant Leakage**:
  - Enforce tenant and ACL filtering *at retrieval time* in vector databases/indexes before chunks enter the prompt.
  - Prevent cross-user memory/cache bleed, strip secrets/PII before sending to third-party model APIs, and verify zero-retention provider agreements.
- **Cost & Model DoS**:
  - Enforce per-user token/rate budgets, context size caps, tool-loop iteration limits, and model timeouts.

## Deliverable Format

- **LLM Security Matrix**: `OWASP LLM Risk | Component (Prompt/RAG/Tool/UI) | Exposure | Deterministic Mitigation`.
