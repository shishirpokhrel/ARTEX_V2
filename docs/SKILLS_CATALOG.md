# ARTEX V2 — Skills Catalog

ARTEX V2 ships with **228 agent skills** (`SKILL.md` format): **105 AppSec, API, Cloud, Infrastructure & Engineering playbooks**, **100 harmless read-only CVE exposure verification playbooks**, and **23 core upstream ARTEX skills**.

Every skill follows the open `SKILL.md` specification and works in **ARTEX V2**, upstream **BaaRai/ARTEX**, **Claude Code**, **Codex**, **OpenCode**, and **Antigravity**.

## Quick Install (Skills-Only)

Install these skills directly into an existing ARTEX installation or coding agent without cloning the entire codebase:

```bash
# Into an existing ARTEX checkout (./skills)
curl -fsSL https://raw.githubusercontent.com/shishirpokhrel/ARTEX_V2/main/scripts/install-skills.sh | bash

# Into Claude Code or Antigravity/Codex
curl -fsSL https://raw.githubusercontent.com/shishirpokhrel/ARTEX_V2/main/scripts/install-skills.sh | bash -s -- --dest ~/.claude/skills
curl -fsSL https://raw.githubusercontent.com/shishirpokhrel/ARTEX_V2/main/scripts/install-skills.sh | bash -s -- --dest ~/.agents/skills
```

## Summary by Category

| Category | Count |
| --- | ---: |
| [Web Application & Vulnerability Verification](#web-application--vulnerability-verification) | 28 |
| [API, GraphQL, gRPC & Webhook Security](#api-graphql-grpc--webhook-security) | 11 |
| [Authentication, Identity & Session Security](#authentication-identity--session-security) | 6 |
| [Cloud, Containers, Kubernetes & IaC](#cloud-containers-kubernetes--iac) | 10 |
| [Network, Infrastructure, OS & Active Directory](#network-infrastructure-os--active-directory) | 13 |
| [Code Audit, Supply Chain, AI & Mobile Security](#code-audit-supply-chain-ai--mobile-security) | 11 |
| [Pentest Operations, Triage, Compliance & Detection](#pentest-operations-triage-compliance--detection) | 14 |
| [Engineering, Architecture, QA & Reliability](#engineering-architecture-qa--reliability) | 12 |
| [Read-Only CVE Exposure Playbooks (2012–2026)](#read-only-cve-exposure-playbooks-20122026) | 100 |
| [Core Upstream ARTEX Skills (`BaaRai/ARTEX`)](#core-upstream-artex-skills-baaraiartex) | 23 |
| **Total** | **228** |

---

## Web Application & Vulnerability Verification

| Skill | Purpose |
| --- | --- |
| [`bfla`](../skills/bfla/SKILL.md) | Verify BFLA (Broken Function Level Authorization) in an authorized scope with approved role accounts. |
| [`browser-storage`](../skills/browser-storage/SKILL.md) | Verify sensitive client-side storage and cleanup in a controlled browser profile. |
| [`business-logic`](../skills/business-logic/SKILL.md) | Verify Business Logic weaknesses in authorized workflows by checking state transitions and documented invariants. |
| [`clickjacking`](../skills/clickjacking/SKILL.md) | Verify frame restrictions for sensitive application actions. |
| [`cors-policy`](../skills/cors-policy/SKILL.md) | Verify browser cross-origin read permissions using test-owned data. |
| [`csrf`](../skills/csrf/SKILL.md) | Verify CSRF (Cross-Site Request Forgery) in authorized browser workflows through controlled state-change tests. |
| [`frontend-spa-audit`](../skills/frontend-spa-audit/SKILL.md) | Audit frontend/SPA security: token storage, DOM sinks, third-party SRI, postMessage, and bundles. |
| [`host-header-trust`](../skills/host-header-trust/SKILL.md) | Verify Host-derived links and routing with controlled, low-impact requests. |
| [`http-request-desync`](../skills/http-request-desync/SKILL.md) | Assess HTTP request-boundary disagreement through configuration and isolated lab evidence. |
| [`http-security-headers`](../skills/http-security-headers/SKILL.md) | Review route-specific browser security headers against the application's threat model. |
| [`idor`](../skills/idor/SKILL.md) | Verify IDOR/BOLA (insecure direct object reference) within an authorized scope using owned accounts and test objects. |
| [`information-disclosure`](../skills/information-disclosure/SKILL.md) | Verify Information Disclosure within an authorized scope by checking access boundaries and sensitive response content. |
| [`insecure-deserialization`](../skills/insecure-deserialization/SKILL.md) | Assess untrusted deserialization through code, configuration, and harmless type-validation evidence. |
| [`insecure-file-upload`](../skills/insecure-file-upload/SKILL.md) | Verify Insecure File Upload in an authorized scope across storage, processing, and access boundaries. |
| [`mass-assignment`](../skills/mass-assignment/SKILL.md) | Verify mass assignment in authorized create and update APIs by testing server-side enforcement of protected fields. |
| [`open-redirect`](../skills/open-redirect/SKILL.md) | Verify open redirects in authorized web and authentication flows by checking the actual final navigation target. |
| [`owasp-top10-audit`](../skills/owasp-top10-audit/SKILL.md) | OWASP Top 10 web application security baseline review, risk mapping, and prioritized remediation. |
| [`path-traversal-lfi-rfi`](../skills/path-traversal-lfi-rfi/SKILL.md) | Verify path traversal, local file inclusion, and remote file inclusion in authorized file-handling features with controlled evidence. |
| [`prototype-pollution`](../skills/prototype-pollution/SKILL.md) | Check attacker-controlled JavaScript object keys with isolated markers and code-path evidence. |
| [`race-condition`](../skills/race-condition/SKILL.md) | Verify a Race Condition in an authorized scope by testing a business invariant on disposable resources. |
| [`rce`](../skills/rce/SKILL.md) | Verify RCE (Remote Code Execution) in an authorized scope with minimal, nonpersistent evidence. |
| [`server-side-template-injection`](../skills/server-side-template-injection/SKILL.md) | Verify server-side template evaluation with inert evidence in an authorized test environment. |
| [`sql-injection`](../skills/sql-injection/SKILL.md) | Verify SQL Injection in authorized endpoints using bounded, low-impact tests of query semantics. |
| [`ssrf`](../skills/ssrf/SKILL.md) | Verify server-side request forgery (SSRF) in authorized URL-fetching workflows using controlled callback evidence. |
| [`third-party-javascript`](../skills/third-party-javascript/SKILL.md) | Review third-party browser scripts and their access to sensitive application data. |
| [`web-cache-private-data`](../skills/web-cache-private-data/SKILL.md) | Verify that shared caches do not serve one test account's data to another. |
| [`xss`](../skills/xss/SKILL.md) | Verify XSS (Cross-Site Scripting) in an authorized application and distinguish actual browser execution from reflection. |
| [`xxe`](../skills/xxe/SKILL.md) | Verify XXE (XML External Entity) parsing weaknesses through controlled, low-impact tests in an authorized assessment. |

## API, GraphQL, gRPC & Webhook Security

| Skill | Purpose |
| --- | --- |
| [`api-contract-testing`](../skills/api-contract-testing/SKILL.md) | Design API contract and schema regression tests: OpenAPI/Protobuf compatibility, Pact, and CI gates. |
| [`api-gateway-audit`](../skills/api-gateway-audit/SKILL.md) | Audit API gateways and reverse proxies: path normalization, header trust, routing, and rate limits. |
| [`api-inventory-version-drift`](../skills/api-inventory-version-drift/SKILL.md) | Find undocumented or deprecated API versions through authorized inventory comparison. |
| [`api-property-authorization`](../skills/api-property-authorization/SKILL.md) | Verify API response-property authorization across owned test roles. |
| [`api-resource-limits`](../skills/api-resource-limits/SKILL.md) | Review API size, rate, and cost controls without stress testing production. |
| [`api-security-specialist`](../skills/api-security-specialist/SKILL.md) | API security auditing across REST, GraphQL, gRPC, and WebSockets: OWASP API Top 10 and hardening. |
| [`graphql-security`](../skills/graphql-security/SKILL.md) | Verify GraphQL resolver authorization and query-cost controls with bounded requests. |
| [`grpc-security-audit`](../skills/grpc-security-audit/SKILL.md) | Audit gRPC services: mTLS, interceptor auth/authz, protobuf validation, and server reflection. |
| [`third-party-api-trust`](../skills/third-party-api-trust/SKILL.md) | Review validation and failure handling at outbound third-party API boundaries. |
| [`webhook-security-audit`](../skills/webhook-security-audit/SKILL.md) | Audit inbound and outbound webhooks: HMAC signing, replay defense, SSRF controls, and retries. |
| [`websocket-security`](../skills/websocket-security/SKILL.md) | Verify WebSocket handshake and message authorization with owned accounts. |

## Authentication, Identity & Session Security

| Skill | Purpose |
| --- | --- |
| [`auth-architecture-audit`](../skills/auth-architecture-audit/SKILL.md) | Audit authentication design, MFA, password hashing, account recovery, and brute-force controls. |
| [`jwt-oidc-auth`](../skills/jwt-oidc-auth/SKILL.md) | Verify JWT validation and OIDC authorization-code flow binding with owned test accounts. |
| [`mfa-enrollment-recovery`](../skills/mfa-enrollment-recovery/SKILL.md) | Verify MFA enrollment, factor changes, and recovery with dedicated test accounts. |
| [`password-reset-recovery`](../skills/password-reset-recovery/SKILL.md) | Verify password reset and account recovery boundaries using owned test accounts. |
| [`saml-sso-audit`](../skills/saml-sso-audit/SKILL.md) | Audit SAML 2.0 SSO implementations: XML signature verification, assertion scoping, and IdP trust. |
| [`session-lifecycle`](../skills/session-lifecycle/SKILL.md) | Verify session rotation, expiration, and logout with owned sessions. |

## Cloud, Containers, Kubernetes & IaC

| Skill | Purpose |
| --- | --- |
| [`aws-security-audit`](../skills/aws-security-audit/SKILL.md) | Audit AWS security posture: IAM, S3, VPC, KMS, IMDSv2, CloudTrail, and multi-account guardrails. |
| [`azure-security-audit`](../skills/azure-security-audit/SKILL.md) | Audit Azure security posture: Entra ID, RBAC, Key Vault, Storage, NSGs, and Managed Identities. |
| [`cloud-finops-cost-architect`](../skills/cloud-finops-cost-architect/SKILL.md) | Optimize cloud architecture costs and FinOps: unit economics, right-sizing, egress traps, and budgets. |
| [`cloud-iam-effective-access`](../skills/cloud-iam-effective-access/SKILL.md) | Review effective AWS IAM permissions through read-only policy and Access Analyzer evidence. |
| [`cloud-object-storage-exposure`](../skills/cloud-object-storage-exposure/SKILL.md) | Verify Amazon S3 access boundaries with policy evidence and owned canaries. |
| [`docker-container-audit`](../skills/docker-container-audit/SKILL.md) | Audit Dockerfiles, container images, runtime privileges, secret layers, and registry trust. |
| [`gcp-security-audit`](../skills/gcp-security-audit/SKILL.md) | Audit GCP security posture: IAM, Workload Identity, VPC Service Controls, GCS, KMS, and audit logs. |
| [`infrastructure-as-code-review`](../skills/infrastructure-as-code-review/SKILL.md) | Review IaC security configuration and deployed drift without planning or applying changes. |
| [`kubernetes-rbac`](../skills/kubernetes-rbac/SKILL.md) | Review Kubernetes role bindings and service-account permissions without exercising privileged actions. |
| [`kubernetes-workload-security`](../skills/kubernetes-workload-security/SKILL.md) | Review live Kubernetes workload isolation and namespace controls from configuration evidence. |

## Network, Infrastructure, OS & Active Directory

| Skill | Purpose |
| --- | --- |
| [`attack-surface-inventory`](../skills/attack-surface-inventory/SKILL.md) | Build an authorized, evidence-backed inventory of externally and internally reachable assessment assets. |
| [`cache-queue-security-audit`](../skills/cache-queue-security-audit/SKILL.md) | Audit Redis, Memcached, Kafka, and RabbitMQ: auth, TLS, tenant key isolation, and cache poisoning. |
| [`dns-email-auth`](../skills/dns-email-auth/SKILL.md) | Review SPF, DKIM, and current DMARC policy with public DNS and owned mailboxes. |
| [`linux-system-hardening`](../skills/linux-system-hardening/SKILL.md) | Audit and harden Linux hosts: SSH, PAM, sudoers, systemd sandboxing, sysctl, nftables, and auditd. |
| [`network-architecture-design`](../skills/network-architecture-design/SKILL.md) | Design enterprise and cloud networks: VPC/CIDR/IPAM, routing, L4/L7 load balancing, VPN, and HA. |
| [`network-segmentation-audit`](../skills/network-segmentation-audit/SKILL.md) | Audit VPC/subnet zoning, firewall rules, zero-trust boundaries, admin access, and egress controls. |
| [`osint-exposure-review`](../skills/osint-exposure-review/SKILL.md) | Defensive external exposure review: public metadata, cert transparency, leaked docs, and repo hygiene. |
| [`smb-signing`](../skills/smb-signing/SKILL.md) | Review SMB signing requirements on authorized clients and servers without relay probes. |
| [`subdomain-takeover`](../skills/subdomain-takeover/SKILL.md) | Verify subdomain takeover candidates in authorized DNS assets through ownership and controlled content evidence. |
| [`tls-service-posture`](../skills/tls-service-posture/SKILL.md) | Assess approved TLS services through normal handshakes and configuration evidence. |
| [`waf-ddos-resilience-audit`](../skills/waf-ddos-resilience-audit/SKILL.md) | Audit edge perimeter defense: WAF tuning, L3/L4/L7 DDoS mitigation, origin hiding, and bot controls. |
| [`windows-ad-security-audit`](../skills/windows-ad-security-audit/SKILL.md) | Audit Windows Server and Active Directory posture: tiering, GPO, Kerberos/NTLM, ADCS, and Sysmon. |
| [`wlan-posture`](../skills/wlan-posture/SKILL.md) | Review authorized wireless LAN authentication, encryption, and segmentation with passive evidence. |

## Code Audit, Supply Chain, AI & Mobile Security

| Skill | Purpose |
| --- | --- |
| [`ci-cd-trust-boundaries`](../skills/ci-cd-trust-boundaries/SKILL.md) | Inspect CI/CD workflow triggers, token permissions, runners, and artifact trust without triggering jobs. |
| [`golang-security-audit`](../skills/golang-security-audit/SKILL.md) | Audit Go services: SQL bindings, html/template, path/zip containment, TLS config, and concurrency. |
| [`java-spring-audit`](../skills/java-spring-audit/SKILL.md) | Audit Java and Spring Boot apps: Spring Security, Actuator exposure, JPA/SQL, Jackson, and SpEL. |
| [`llm-ai-security-audit`](../skills/llm-ai-security-audit/SKILL.md) | Audit AI/LLM apps against OWASP LLM Top 10: prompt injection, tool sandboxing, RAG, and data leaks. |
| [`mobile-local-data`](../skills/mobile-local-data/SKILL.md) | Check whether a mobile app exposes sensitive data in local storage, logs, or backups using test data. |
| [`mobile-network-trust`](../skills/mobile-network-trust/SKILL.md) | Verify mobile transport and server identity checks with controlled app and endpoint evidence. |
| [`nodejs-typescript-audit`](../skills/nodejs-typescript-audit/SKILL.md) | Audit Node.js, Express, and Next.js apps: prototype pollution, SSR/RSC boundaries, and npm safety. |
| [`python-backend-audit`](../skills/python-backend-audit/SKILL.md) | Audit Python backends (FastAPI, Django, Flask): ORM safety, Jinja2, YAML/pickle, and ASGI/WSGI. |
| [`repository-secrets-review`](../skills/repository-secrets-review/SKILL.md) | Find and triage exposed credentials in authorized repositories without using or revealing them. |
| [`software-artifact-provenance`](../skills/software-artifact-provenance/SKILL.md) | Verify deployed artifact identity, provenance, and dependency records through read-only evidence. |
| [`supply-chain-sca-audit`](../skills/supply-chain-sca-audit/SKILL.md) | Audit third-party dependencies, lockfiles, SBOMs, CVE reachability, and typosquatting controls. |

## Pentest Operations, Triage, Compliance & Detection

| Skill | Purpose |
| --- | --- |
| [`compliance-governance-audit`](../skills/compliance-governance-audit/SKILL.md) | Audit compliance readiness (SOC 2, ISO 27001, PCI-DSS, HIPAA, NIST): controls, evidence, and gaps. |
| [`detection-engineering`](../skills/detection-engineering/SKILL.md) | Design high-signal SIEM/Sigma/log detections mapped to MITRE ATT&CK with low false-positive tuning. |
| [`evidence-handling`](../skills/evidence-handling/SKILL.md) | Capture minimal reproducible security evidence while protecting credentials and sensitive data. |
| [`incident-responder`](../skills/incident-responder/SKILL.md) | Incident response and DFIR: triage, containment, UTC timelines, IOCs, recovery, and postmortems. |
| [`logging-monitoring-audit`](../skills/logging-monitoring-audit/SKILL.md) | Audit security logging, audit trails, log injection/PII scrubbing, SIEM detections, and alert hygiene. |
| [`pentester`](../skills/pentester/SKILL.md) | Authorized security assessment methodology: recon, OWASP/API/auth review, validation, and reporting. |
| [`privacy-pii-audit`](../skills/privacy-pii-audit/SKILL.md) | Audit PII data flows, minimization, retention, masking, consent, and GDPR/CCPA privacy controls. |
| [`remediation-retest`](../skills/remediation-retest/SKILL.md) | Verify that a reported weakness is fixed without broadening the original proof. |
| [`scope-and-rules-of-engagement`](../skills/scope-and-rules-of-engagement/SKILL.md) | Establish authorized targets, allowed methods, safety limits, and escalation paths before a penetration test. |
| [`security-engineer`](../skills/security-engineer/SKILL.md) | Application and infrastructure security engineering: threat analysis, secure design, and hardening. |
| [`security-report-writer`](../skills/security-report-writer/SKILL.md) | Write executive and technical security assessment reports, redacted evidence, roadmaps, and retests. |
| [`third-party-vendor-risk`](../skills/third-party-vendor-risk/SKILL.md) | Assess third-party SaaS, SDK, and API integrations: data boundaries, OAuth scopes, and vendor risk. |
| [`threat-modeler`](../skills/threat-modeler/SKILL.md) | Threat modeling: DFDs, trust boundaries, STRIDE/LINDDUN analysis, attack trees, and risk registers. |
| [`vulnerability-triage-cvss`](../skills/vulnerability-triage-cvss/SKILL.md) | Validate security findings, eliminate false positives, score CVSS v3.1/v4.0, and prioritize risk. |

## Engineering, Architecture, QA & Reliability

| Skill | Purpose |
| --- | --- |
| [`accessibility-ux-qa`](../skills/accessibility-ux-qa/SKILL.md) | Audit WCAG 2.2 AA accessibility and UX quality: semantic HTML, ARIA, keyboard, contrast, and states. |
| [`code-reviewer`](../skills/code-reviewer/SKILL.md) | Structured security and engineering PR review: bugs, vulnerabilities, races, and test coverage. |
| [`database-engineer`](../skills/database-engineer/SKILL.md) | Database engineering and security: schema design, SQL tuning, safe migrations, RBAC, and backups. |
| [`devsecops-engineer`](../skills/devsecops-engineer/SKILL.md) | DevSecOps and cloud security: CI/CD hardening, container/K8s/IaC reviews, IAM, and secrets hygiene. |
| [`disaster-recovery-bcp`](../skills/disaster-recovery-bcp/SKILL.md) | Architect disaster recovery and business continuity: RPO/RTO, backups, failover tiers, and DR drills. |
| [`distributed-systems-architect`](../skills/distributed-systems-architect/SKILL.md) | Design distributed and event-driven systems: consistency, outbox/sagas, idempotency, and sharding. |
| [`performance-load-testing`](../skills/performance-load-testing/SKILL.md) | Plan and analyze load, stress, soak, and spike tests: workload models, p95/p99 SLAs, and bottlenecks. |
| [`qa-engineer`](../skills/qa-engineer/SKILL.md) | Quality assurance: risk-based test plans, edge-case testing, automation, bug triage, and QA gates. |
| [`senior-developer`](../skills/senior-developer/SKILL.md) | Production software engineering: idiomatic implementation, root-cause fixes, refactoring, and tests. |
| [`solution-architect`](../skills/solution-architect/SKILL.md) | System design and solution architecture: topology, API/data contracts, trade-offs, and ADRs. |
| [`sre-reliability-engineer`](../skills/sre-reliability-engineer/SKILL.md) | SRE and reliability: SLIs/SLOs, observability, latency profiling, resilience patterns, and runbooks. |
| [`system-troubleshooting-perf`](../skills/system-troubleshooting-perf/SKILL.md) | Diagnose OS and runtime bottlenecks: CPU, memory/OOM, disk I/O, sockets, ulimits, and systemd. |

## Read-Only CVE Exposure Playbooks (2012–2026)

These **100 CVE skills** verify exposure through **authorized, harmless, read-only build and configuration evidence** (vendor patch/backport checks, official advisory citations, and explicit false-positive caveats) rather than sending destructive exploit payloads.

| Skill | CVE & Scope |
| --- | --- |
| [`check-cve-2026-109619`](../skills/check-cve-2026-109619/SKILL.md) | Check CVE-2026-109619 in PHP: PHP core / PHP2Shell (Remote code execution from stale request-global state) through authorized, read-only build and configuration evidence. |
| [`check-cve-2026-109618`](../skills/check-cve-2026-109618/SKILL.md) | Check CVE-2026-109618 in PHP: PHP core / PHP2Shell (Remote code execution from out-of-memory state corruption) through authorized, read-only build and configuration evidence. |
| [`check-cve-2025-55182`](../skills/check-cve-2025-55182/SKILL.md) | Check CVE-2025-55182 in React Server Components: Flight protocol / React2Shell (Unauthenticated remote code execution on vulnerable servers) through authorized, read-only build and configuration evidence. |
| [`check-cve-2025-32432`](../skills/check-cve-2025-32432/SKILL.md) | Check CVE-2025-32432 in Craft CMS: Craft CMS core (Unauthenticated remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2025-29927`](../skills/check-cve-2025-29927/SKILL.md) | Check CVE-2025-29927 in Next.js: Middleware authorization bypass (Authentication or authorization bypass) through authorized, read-only build and configuration evidence. |
| [`check-cve-2025-24813`](../skills/check-cve-2025-24813/SKILL.md) | Check CVE-2025-24813 in Apache Tomcat: Partial PUT handling (Information disclosure or remote code execution in specific configurations) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-6385`](../skills/check-cve-2024-6385/SKILL.md) | Check CVE-2024-6385 in GitLab: CI/CD pipeline authorization (Pipeline execution under another user's identity) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-5655`](../skills/check-cve-2024-5655/SKILL.md) | Check CVE-2024-5655 in GitLab: CI/CD pipeline authorization (Pipeline execution under another user's identity) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-56337`](../skills/check-cve-2024-56337/SKILL.md) | Check CVE-2024-56337 in Apache Tomcat: Incomplete race-condition fix (Remote code execution under related file-system conditions) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-53677`](../skills/check-cve-2024-53677/SKILL.md) | Check CVE-2024-53677 in Apache Struts: FileUploadInterceptor (Remote code execution through upload parameter handling) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-50379`](../skills/check-cve-2024-50379/SKILL.md) | Check CVE-2024-50379 in Apache Tomcat: Default Servlet write handling (Remote code execution through a file-system race) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-4577`](../skills/check-cve-2024-4577/SKILL.md) | Check CVE-2024-4577 in PHP: PHP-CGI on Windows (Remote code execution through command-line argument injection) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-45216`](../skills/check-cve-2024-45216/SKILL.md) | Check CVE-2024-45216 in Apache Solr: PKIAuthenticationPlugin path handling (Authentication bypass for protected Solr APIs) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-45195`](../skills/check-cve-2024-45195/SKILL.md) | Check CVE-2024-45195 in Apache OFBiz: Forced browsing of services (Remote code execution through authorization bypass) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-38856`](../skills/check-cve-2024-38856/SKILL.md) | Check CVE-2024-38856 in Apache OFBiz: Incorrect authorization (Remote code execution via protected functionality) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-38475`](../skills/check-cve-2024-38475/SKILL.md) | Check CVE-2024-38475 in Apache HTTP Server: mod_rewrite substitutions (Source disclosure or code execution under unsafe rewrite rules) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-36104`](../skills/check-cve-2024-36104/SKILL.md) | Check CVE-2024-36104 in Apache OFBiz: Path normalization (Authentication bypass leading to remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-34102`](../skills/check-cve-2024-34102/SKILL.md) | Check CVE-2024-34102 in Magento Open Source / Adobe Commerce: XML parsing / CosmicSting (Unauthenticated XML external entity flaw with arbitrary code execution impact) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-32113`](../skills/check-cve-2024-32113/SKILL.md) | Check CVE-2024-32113 in Apache OFBiz: Request path handling (Authentication bypass and remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-23897`](../skills/check-cve-2024-23897/SKILL.md) | Check CVE-2024-23897 in Jenkins: CLI argument parser (Arbitrary file read with potential code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2024-0402`](../skills/check-cve-2024-0402/SKILL.md) | Check CVE-2024-0402 in GitLab: Workspace file operations (Arbitrary file write on the GitLab server) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-7028`](../skills/check-cve-2023-7028/SKILL.md) | Check CVE-2023-7028 in GitLab: Password-reset email handling (Account takeover through reset-token routing) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-51467`](../skills/check-cve-2023-51467/SKILL.md) | Check CVE-2023-51467 in Apache OFBiz: Authentication bypass (Remote code execution via unauthenticated services) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-50164`](../skills/check-cve-2023-50164/SKILL.md) | Check CVE-2023-50164 in Apache Struts: File upload interceptor (Remote code execution through upload path handling) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-4966`](../skills/check-cve-2023-4966/SKILL.md) | Check CVE-2023-4966 (CitrixBleed) in Citrix NetScaler ADC and Gateway: gateway session handling (session information disclosure) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-46604`](../skills/check-cve-2023-46604/SKILL.md) | Check CVE-2023-46604 (ActiveMQ OpenWire RCE) in Apache ActiveMQ Classic: OpenWire protocol (Remote code execution from unsafe class instantiation) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-44487`](../skills/check-cve-2023-44487/SKILL.md) | Check CVE-2023-44487 (HTTP/2 Rapid Reset) in HTTP/2 server implementations: HTTP/2 stream reset handling (denial of service) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-41064`](../skills/check-cve-2023-41064/SKILL.md) | Check CVE-2023-41064 in Apple iOS, iPadOS, and macOS: ImageIO (code execution through crafted image) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-41061`](../skills/check-cve-2023-41061/SKILL.md) | Check CVE-2023-41061 in Apple iOS, iPadOS, and watchOS: Wallet attachment validation (code execution through crafted attachment) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-38831`](../skills/check-cve-2023-38831/SKILL.md) | Check CVE-2023-38831 in WinRAR: archive preview and file association (code execution through crafted archive) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-36847`](../skills/check-cve-2023-36847/SKILL.md) | Check CVE-2023-36847 in Juniper Junos OS on EX: J-Web file upload handling (unauthenticated arbitrary file upload in an RCE chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-36846`](../skills/check-cve-2023-36846/SKILL.md) | Check CVE-2023-36846 in Juniper Junos OS on SRX: J-Web file upload handling (unauthenticated arbitrary file upload in an RCE chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-36845`](../skills/check-cve-2023-36845/SKILL.md) | Check CVE-2023-36845 in Juniper Junos OS on EX and SRX: J-Web PHP environment-variable handling (unauthenticated remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-36844`](../skills/check-cve-2023-36844/SKILL.md) | Check CVE-2023-36844 in Juniper Junos OS on EX: J-Web PHP environment-variable handling (security control bypass in an RCE chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-3519`](../skills/check-cve-2023-3519/SKILL.md) | Check CVE-2023-3519 (NetScaler RCE) in Citrix NetScaler ADC and Gateway: appliance management and gateway services (remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-35081`](../skills/check-cve-2023-35081/SKILL.md) | Check CVE-2023-35081 in Ivanti Endpoint Manager Mobile: file-write authorization (arbitrary file write) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-35078`](../skills/check-cve-2023-35078/SKILL.md) | Check CVE-2023-35078 in Ivanti Endpoint Manager Mobile: API authentication (authentication bypass) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-34362`](../skills/check-cve-2023-34362/SKILL.md) | Check CVE-2023-34362 in Progress MOVEit Transfer: web application database interface (unauthorized data access and remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-2868`](../skills/check-cve-2023-2868/SKILL.md) | Check CVE-2023-2868 in Barracuda Email Security Gateway: attachment processing (remote command execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-27997`](../skills/check-cve-2023-27997/SKILL.md) | Check CVE-2023-27997 in Fortinet FortiOS and FortiProxy: SSL VPN (remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-27350`](../skills/check-cve-2023-27350/SKILL.md) | Check CVE-2023-27350 in PaperCut MF and NG: application server authentication (authentication bypass and remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-25690`](../skills/check-cve-2023-25690/SKILL.md) | Check CVE-2023-25690 in Apache HTTP Server: mod_proxy request handling (HTTP request smuggling) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-23397`](../skills/check-cve-2023-23397/SKILL.md) | Check CVE-2023-23397 in Microsoft Outlook for Windows: reminder and messaging handling (NTLM credential exposure) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-22527`](../skills/check-cve-2023-22527/SKILL.md) | Check CVE-2023-22527 in Atlassian Confluence: OGNL template injection (Unauthenticated remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-22518`](../skills/check-cve-2023-22518/SKILL.md) | Check CVE-2023-22518 in Atlassian Confluence: Improper authorization / backup restore (Unauthenticated instance takeover and loss of confidentiality, integrity, or availability) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-22515`](../skills/check-cve-2023-22515/SKILL.md) | Check CVE-2023-22515 in Atlassian Confluence: Setup/authentication workflow (Privilege escalation to administrative access) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-20273`](../skills/check-cve-2023-20273/SKILL.md) | Check CVE-2023-20273 in Cisco IOS XE: web UI command handling (privilege escalation to root in a vulnerability chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-20198`](../skills/check-cve-2023-20198/SKILL.md) | Check CVE-2023-20198 in Cisco IOS XE: web UI (privilege escalation) through authorized, read-only build and configuration evidence. |
| [`check-cve-2023-0669`](../skills/check-cve-2023-0669/SKILL.md) | Check CVE-2023-0669 in Fortra GoAnywhere MFT: administrator console (remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-47966`](../skills/check-cve-2022-47966/SKILL.md) | Check CVE-2022-47966 in Zoho ManageEngine products: SAML SSO processing (remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-42889`](../skills/check-cve-2022-42889/SKILL.md) | Check CVE-2022-42889 in Apache Commons Text: StringSubstitutor / Text4Shell (Potential remote code execution from unsafe variable lookup) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-42475`](../skills/check-cve-2022-42475/SKILL.md) | Check CVE-2022-42475 in Fortinet FortiOS: SSL VPN (remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-41040`](../skills/check-cve-2022-41040/SKILL.md) | Check CVE-2022-41040 (ProxyNotShell SSRF) in Microsoft Exchange Server: autodiscover request handling (server-side request forgery) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-40684`](../skills/check-cve-2022-40684/SKILL.md) | Check CVE-2022-40684 in Fortinet FortiOS, FortiProxy, and FortiSwitchManager: administrative interface authentication (authentication bypass) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-3236`](../skills/check-cve-2022-3236/SKILL.md) | Check CVE-2022-3236 in Sophos Firewall: User Portal and Webadmin (remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-31199`](../skills/check-cve-2022-31199/SKILL.md) | Check CVE-2022-31199 in Netwrix Auditor server and User Activity agents: User Activity Video Recording component and server service (remote code execution on server or monitored endpoint) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-30190`](../skills/check-cve-2022-30190/SKILL.md) | Check CVE-2022-30190 (Follina) in Microsoft Windows: Microsoft Support Diagnostic Tool (remote code execution through crafted document) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-26134`](../skills/check-cve-2022-26134/SKILL.md) | Check CVE-2022-26134 in Atlassian Confluence: OGNL injection (Unauthenticated remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-22965`](../skills/check-cve-2022-22965/SKILL.md) | Check CVE-2022-22965 in Spring Framework: Spring MVC / Spring4Shell (Remote code execution in specific Java deployment combinations) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-22963`](../skills/check-cve-2022-22963/SKILL.md) | Check CVE-2022-22963 in Spring Cloud Function: Function routing expression (Remote code execution through expression evaluation) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-22960`](../skills/check-cve-2022-22960/SKILL.md) | Check CVE-2022-22960 in VMware Workspace ONE Access, Identity Manager, and vRealize Automation 7.6: local support-script permissions (local privilege escalation to root) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-22954`](../skills/check-cve-2022-22954/SKILL.md) | Check CVE-2022-22954 in VMware Workspace ONE Access and Identity Manager, including embedded vIDM: web application template handling (unauthenticated remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-22947`](../skills/check-cve-2022-22947/SKILL.md) | Check CVE-2022-22947 in Spring Cloud Gateway: Actuator gateway endpoint (Remote code execution through management route configuration) through authorized, read-only build and configuration evidence. |
| [`check-cve-2022-1388`](../skills/check-cve-2022-1388/SKILL.md) | Check CVE-2022-1388 in F5 BIG-IP: iControl REST (authentication bypass and remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-45046`](../skills/check-cve-2021-45046/SKILL.md) | Check CVE-2021-45046 (Log4j follow-up) in Apache Log4j: log4j-core lookup handling (Remote code execution or denial of service under affected configurations) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-44228`](../skills/check-cve-2021-44228/SKILL.md) | Check CVE-2021-44228 in Apache Log4j: log4j-core / Log4Shell (Remote code execution through unsafe lookup processing) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-42013`](../skills/check-cve-2021-42013/SKILL.md) | Check CVE-2021-42013 in Apache HTTP Server: Path normalization follow-on (Path traversal and possible remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-41773`](../skills/check-cve-2021-41773/SKILL.md) | Check CVE-2021-41773 in Apache HTTP Server: Path normalization (Path traversal and possible remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-40539`](../skills/check-cve-2021-40539/SKILL.md) | Check CVE-2021-40539 in Zoho ManageEngine ADSelfService Plus: REST API authentication (authentication bypass and remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-4034`](../skills/check-cve-2021-4034/SKILL.md) | Check CVE-2021-4034 (PwnKit) in Polkit on Linux: pkexec (local privilege escalation) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-34523`](../skills/check-cve-2021-34523/SKILL.md) | Check CVE-2021-34523 in Microsoft Exchange Server: Exchange PowerShell authorization (privilege escalation in an exploitation chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-34473`](../skills/check-cve-2021-34473/SKILL.md) | Check CVE-2021-34473 (ProxyShell) in Microsoft Exchange Server: Exchange PowerShell request routing (remote code execution chain risk) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-31207`](../skills/check-cve-2021-31207/SKILL.md) | Check CVE-2021-31207 in Microsoft Exchange Server: Exchange security controls (security feature bypass in an exploitation chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-27860`](../skills/check-cve-2021-27860/SKILL.md) | Check CVE-2021-27860 in FatPipe WARP, MPVPN, and IPVPN: VPN appliance web management interface (unrestricted file upload and code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-27065`](../skills/check-cve-2021-27065/SKILL.md) | Check CVE-2021-27065 in Microsoft Exchange Server: Exchange ECP file-write controls (authenticated arbitrary file write in ProxyLogon chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-26858`](../skills/check-cve-2021-26858/SKILL.md) | Check CVE-2021-26858 in Microsoft Exchange Server: Exchange OAB file-write controls (authenticated arbitrary file write in ProxyLogon chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-26857`](../skills/check-cve-2021-26857/SKILL.md) | Check CVE-2021-26857 in Microsoft Exchange Server: Unified Messaging deserialization (remote code execution in ProxyLogon chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-26855`](../skills/check-cve-2021-26855/SKILL.md) | Check CVE-2021-26855 (ProxyLogon) in Microsoft Exchange Server: Exchange web request handling (server-side request forgery in ProxyLogon chain) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-26084`](../skills/check-cve-2021-26084/SKILL.md) | Check CVE-2021-26084 in Atlassian Confluence: OGNL expression handling (Unauthenticated remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-22986`](../skills/check-cve-2021-22986/SKILL.md) | Check CVE-2021-22986 in F5 BIG-IP and BIG-IQ: iControl REST management interface (remote command execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-22205`](../skills/check-cve-2021-22205/SKILL.md) | Check CVE-2021-22205 in GitLab: ExifTool image metadata processing (Remote code execution via malicious image processing) through authorized, read-only build and configuration evidence. |
| [`check-cve-2021-20016`](../skills/check-cve-2021-20016/SKILL.md) | Check CVE-2021-20016 in SonicWall SMA 100 series: VPN web interface (unauthorized data access) through authorized, read-only build and configuration evidence. |
| [`check-cve-2020-5902`](../skills/check-cve-2020-5902/SKILL.md) | Check CVE-2020-5902 in F5 BIG-IP: Traffic Management User Interface (remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2020-1938`](../skills/check-cve-2020-1938/SKILL.md) | Check CVE-2020-1938 in Apache Tomcat: AJP connector / Ghostcat (File disclosure and possible code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2020-17530`](../skills/check-cve-2020-17530/SKILL.md) | Check CVE-2020-17530 in Apache Struts: OGNL expression evaluation (Remote code execution through double evaluation) through authorized, read-only build and configuration evidence. |
| [`check-cve-2020-1472`](../skills/check-cve-2020-1472/SKILL.md) | Check CVE-2020-1472 (Zerologon) in Microsoft Windows Server: Netlogon Remote Protocol (domain controller compromise) through authorized, read-only build and configuration evidence. |
| [`check-cve-2019-19781`](../skills/check-cve-2019-19781/SKILL.md) | Check CVE-2019-19781 in Citrix ADC, Gateway, and SD-WAN WANOP 4000-WO/4100-WO/5000-WO/5100-WO: ADC/Gateway web service or embedded WANOP load-balancer instance (unauthorized file access and remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2019-17558`](../skills/check-cve-2019-17558/SKILL.md) | Check CVE-2019-17558 in Apache Solr: Velocity Response Writer (Remote code execution via unsafe template configuration) through authorized, read-only build and configuration evidence. |
| [`check-cve-2019-11510`](../skills/check-cve-2019-11510/SKILL.md) | Check CVE-2019-11510 in Pulse Connect Secure: VPN web service (sensitive file disclosure) through authorized, read-only build and configuration evidence. |
| [`check-cve-2019-1003000`](../skills/check-cve-2019-1003000/SKILL.md) | Check CVE-2019-1003000 in Jenkins: Script Security plugin sandbox (Sandbox escape and controller code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2019-0708`](../skills/check-cve-2019-0708/SKILL.md) | Check CVE-2019-0708 (BlueKeep) in Microsoft Windows: Remote Desktop Services (remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2018-7602`](../skills/check-cve-2018-7602/SKILL.md) | Check CVE-2018-7602 in Drupal: Drupal core form rendering (Remote code execution through related rendering flaw) through authorized, read-only build and configuration evidence. |
| [`check-cve-2018-7600`](../skills/check-cve-2018-7600/SKILL.md) | Check CVE-2018-7600 in Drupal: Drupal core / Drupalgeddon2 (Unauthenticated remote code execution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2018-13379`](../skills/check-cve-2018-13379/SKILL.md) | Check CVE-2018-13379 in Fortinet FortiOS: SSL VPN web portal (sensitive file disclosure) through authorized, read-only build and configuration evidence. |
| [`check-cve-2018-11776`](../skills/check-cve-2018-11776/SKILL.md) | Check CVE-2018-11776 in Apache Struts: Namespace/action mapping (Remote code execution through unsafe namespace resolution) through authorized, read-only build and configuration evidence. |
| [`check-cve-2018-1000861`](../skills/check-cve-2018-1000861/SKILL.md) | Check CVE-2018-1000861 in Jenkins: Stapler URL method dispatch (Remote code execution through unintended method invocation) through authorized, read-only build and configuration evidence. |
| [`check-cve-2017-5638`](../skills/check-cve-2017-5638/SKILL.md) | Check CVE-2017-5638 in Apache Struts: Jakarta Multipart parser (Remote code execution during multipart error handling) through authorized, read-only build and configuration evidence. |
| [`check-cve-2017-11882`](../skills/check-cve-2017-11882/SKILL.md) | Check CVE-2017-11882 in Microsoft Office: Equation Editor (remote code execution through crafted document) through authorized, read-only build and configuration evidence. |
| [`check-cve-2017-0199`](../skills/check-cve-2017-0199/SKILL.md) | Check CVE-2017-0199 in Microsoft Office and WordPad: OLE document handling (remote code execution through crafted document) through authorized, read-only build and configuration evidence. |
| [`check-cve-2012-1823`](../skills/check-cve-2012-1823/SKILL.md) | Check CVE-2012-1823 (PHP-CGI argument injection) in PHP: PHP-CGI (Remote code execution through CGI argument handling) through authorized, read-only build and configuration evidence. |

## Core Upstream ARTEX Skills (`BaaRai/ARTEX`)

Inherited from upstream [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX) (23 skills):

| Skill | Purpose |
| --- | --- |
| [`ad-network-audit`](../skills/ad-network-audit/SKILL.md) | Invoke this skill when the task is an authorized audit of Active Directory or of internal network segmentation: inventory of SMB, LDAP, Kerberos and WinRM services, SMB and LDAP signing, anonymous sessions, share permissions, Kerberos delegation and weak service accounts, domain trusts, and the boundaries between network segments. |
| [`ai-app-security`](../skills/ai-app-security/SKILL.md) | Invoke this skill when the task is authorized offensive testing of AI-enabled web applications: LLM chat/assistant endpoints, RAG knowledge bases, agentic tool-use workflows, and MCP (Model Context Protocol) servers (OWASP LLM Top 10, indirect prompt injection, cross-tenant RAG leakage, tool abuse, and OOB exfiltration verification). |
| [`android-device`](../skills/android-device/SKILL.md) | Device procedures for the android_apk workflow on an authorized Android target: launch exported activities, services and receivers, deliver deep links and intent extras, query content providers, read logcat, inspect app storage and shared preferences, and capture app traffic when the build trusts user certificates or is a debug build. Invoke after android-surface has seeded the coverage frontier and the task has a device, to close the device-required cells with evidence. TLS pinning and root or emulator detection are recorded as observed controls, never bypassed. |
| [`android-surface`](../skills/android-surface/SKILL.md) | Deterministic static surface extraction for an Android APK from an authorized target: manifest components (activities, services, receivers, providers), exported flags, intent filters and deep links, permissions, network security config, embedded hosts/URLs/secrets and native libraries, without running the app or using the network. Invoke when a task has an APK artifact and needs its attack surface enumerated or an Android testing plan. |
| [`api-recon`](../skills/api-recon/SKILL.md) | Invoke this skill when collecting a website's API endpoints. |
| [`api-security`](../skills/api-security/SKILL.md) | Invoke this skill when the task is authorized offensive testing of a REST, GraphQL, WebSocket, or SOAP API beyond recon: authentication and authorization flaws (BOLA, IDOR, BFLA), JWT and OAuth weaknesses, GraphQL-specific abuse, input validation, business logic, rate-limit trust confusion, and excessive data exposure. |
| [`bbot-recon`](../skills/bbot-recon/SKILL.md) | Invoke this skill when a hunt task needs breadth-first recon on an authorized target: subdomain enumeration, subdomain-takeover surface, archived URLs, parameter mining, IP/ASN enrichment, or when one-shot tools (subfinder, httpx, nuclei) would need manual piping between steps. Runs bbot (recursive event-graph scanner, installed in the image) under hard program-policy gates: passive zero-touch mode when scanners are banned, active modules only when the program allows them. |
| [`binary-security-review`](../skills/binary-security-review/SKILL.md) | Invoke this skill when the task is an authorized security review of a compiled program or library: compiler hardening (PIE, NX, RELRO, stack canaries, FORTIFY, CFG), static and dynamic analysis method, memory safety and input parsing weaknesses, and reproducible proof of a defect. Use ghidra or rea for the analysis itself. |
| [`cloud-k8s-audit`](../skills/cloud-k8s-audit/SKILL.md) | Invoke this skill when the task is an authorized configuration audit of Kubernetes, containers or a cloud account: RBAC and least privilege, exposure of Secrets, ConfigMaps and the API server, pod and container posture (capabilities, hostPath, mounted sockets, seccomp, AppArmor), network policies, and cloud metadata service settings (IMDSv1 or IMDSv2). |
| [`codeaudit`](../skills/codeaudit/SKILL.md) | Invoke this skill when the task is a white-box audit of source code the operator provided or fetched (a plugin, an application, a repository). Attacker-first forward analysis from every user-controllable input to dangerous sinks, adversarial verification, PoC with measured impact. |
| [`edr-bypass-re`](../skills/edr-bypass-re/SKILL.md) | Invoke this skill for authorized adversary-simulation work that must understand and evaluate endpoint defense telemetry: mapping what an EDR or AV actually monitors (user-mode hooks, kernel callbacks, ETW providers, AMSI), surveying installed hooks from memory, and evaluating countermeasure combinations in an isolated lab, mapped to MITRE ATT&CK T1562. |
| [`electron-fuses`](../skills/electron-fuses/SKILL.md) | Offline, read-only Electron binary fuse wire and ASAR header hardening checker. Decodes V1 fuse flags, embedded Electron version strings, ASAR header structure, and macOS CVE-2026-70597 patch status without executing target binaries or touching the network. |
| [`finding-evidence`](../skills/finding-evidence/SKILL.md) | Invoke when recording, reporting, or verifying a vulnerability finding in ARTEX, or when proving a goal. Require verbatim evidence bound to real captured HTTP traffic: use record_fact for exploration, report_finding only for confirmed vulns, bind_finding_traffic + update_finding_report with exact evidence quotes, prove_goal with verified provenance; keep third-party intel separate; never fabricate traffic ids, quotes, or reproducible proof; honor evidence_version. |
| [`ghidra`](../skills/ghidra/SKILL.md) | Static reverse engineering of native binaries through a self-hosted Ghidra sidecar: decompile functions, rank attack surface, extract strings and imports. Invoke when a task has a compiled artifact (ELF, PE, Mach-O, .so/.dll inside an APK or JAR) and needs to know what it does, which functions parse untrusted input, or where secrets and endpoints are embedded. |
| [`greybox-source`](../skills/greybox-source/SKILL.md) | Deterministic grey-box web source surface extraction and coverage frontier seeding: inventory HTTP routes, auth hints, and bounded secret-redacted static sinks (sqli, rce, ssrf, path_traversal, deserialization, ssti, open_redirect, xss, hardcoded_secret) from an authorized target repository without executing application code, then seed ARTEX coverage frontier cells via ingest_source_surface. |
| [`gsc-sast`](../skills/gsc-sast/SKILL.md) | When target source code, Git repos, dependency manifests, or build artifacts are exposed, call GSC MCP for SAST/SCA/secret scanning producing verifiable code-level findings with PoC verification. |
| [`homoglyph`](../skills/homoglyph/SKILL.md) | Opt-in, deterministic homoglyph test-vector generator for authorized Unicode normalization testing across input validation, WAF/proxy, and backend layers. |
| [`nuclei-scan`](../skills/nuclei-scan/SKILL.md) | Invoke this skill to run nuclei template scans on an authorized, in-scope target and turn the matches into evidence-backed facts: template detection of known CVEs, misconfigurations, exposures, default credentials and tech fingerprints, gated by program policy and severity, routed through the recording proxy, and ingested with ingest_scan_output (nuclei-jsonl) so the raw output never enters context. A nuclei match is a lead, not a finding until it is independently reproduced and bound to captured traffic. |
| [`patch-diff`](../skills/patch-diff/SKILL.md) | Invoke this skill when the task is recovering a vulnerability from a vendor fix: a CVE with a patch but no public PoC, Patch Tuesday triage, a distribution backport gap, or a closed-source security patch that needs root-cause analysis. Diff the patched and unpatched builds, infer the bug class from the added guards, and verify with a PoC that crashes only the unpatched build. |
| [`playwright-cli`](../skills/playwright-cli/SKILL.md) | Automate browser interactions, test web pages and work with Playwright tests. |
| [`rea`](../skills/rea/SKILL.md) | Reverse-engineer binaries and application packages (ELF, PE, Mach-O, APK, IPA, HAP, WASM, ZIP/JAR containers, JavaScript bundles) through the rea MCP server running on the host. Invoke when a task needs static analysis of a compiled or packaged target: embedded secrets, hardcoded endpoints, native library review, string and constant extraction, managed code structure, or deobfuscation. |
| [`scopesentry`](../skills/scopesentry/SKILL.md) | Manage the security scanning platform (projects, tasks, templates, assets, nodes) through the ScopeSentry MCP. Invoke this skill when the task needs ScopeSentry operations: creating scans, querying assets, or reading scan results. |
| [`third-party-code-review`](../skills/third-party-code-review/SKILL.md) | Mandatory before using any third-party code (public exploits/PoCs, GitHub raw files, gists, cloned repos, pip/npm/go packages, scripts piped to a shell). Read it whenever you are about to download, clone, install or run code you did not write yourself. Explains the operator-approval gate, how to pre-audit the code, and the SHA-256 blocklist. |
