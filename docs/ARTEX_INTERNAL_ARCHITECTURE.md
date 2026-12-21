# ARTEX — Internal Architecture & Working Guide

This document explains how **ARTEX** (Autonomous AI Penetration Testing System) works internally, tracing every subsystem from process startup and database design to multi-agent scheduling, MITM traffic capture, safety interception, and reporting.

---

## 1. High-Level System Overview

ARTEX is a **Go monolithic backend** (`cmd/artex`) with an **embedded Next.js frontend** (`web/`, bundled via `go:embed` with `-tags embedui`), backed by **PostgreSQL** (`db/`) and a local **SQLite + blob store** for captured HTTP traffic (`traffic/`) and immutable finding evidence (`evidence/`).

Agent execution is built on top of the **`norma` SDK** (`agentcore`, `tool`, `hook`, `permission`, `harness`, `transcript`, `llm`), which provides the LLM loop, tool calling, context compaction, and transcript persistence.

```mermaid
flowchart TB
  subgraph FE["Frontend (Next.js static export embedded in Go binary)"]
    UI["Dashboard · Tasks · Exploration Graph · Asset Coverage Map · Traffic · Chat · Intercept · Settings"]
  end

  subgraph SRV["server/ (net/http · JWT · SSE)"]
    API["REST /api/* & SSE Broadcaster"]
    MGR["Manager (Task, Store, LLM, Proxy, Enrich lifecycle)"]
    ENG["Engine (plannerLoop + N workerLoops + Deadline Coordinator)"]
  end

  subgraph AG["agent/ (norma SDK)"]
    GO["Goals Decomposer (goals.go)"]
    PL["Planner (planner.go)"]
    WK["Workers xN (worker.go)"]
    MA["MainAgent / Human-in-the-Loop (mainagent.go)"]
    RT["Vulnerability Retester (retester.go)"]
  end

  subgraph DATA["Persistence Layer"]
    PG[("PostgreSQL (db/)\nAsset Graph · Exploration Graph\nFindings · Config · Intercept")]
    TR[("Traffic Store (traffic/)\nSQLite FTS5 + Content-Addressed Blobs")]
    EV[("Evidence Store (evidence/)\nImmutable SHA-256 Blobs")]
    TX[("Transcripts (data/transcripts/)\nJSONL LLM Histories")]
  end

  subgraph SUB["Support & Safety Subsystems"]
    PX["MITM Recording Proxy (:8788)"]
    GD["Guard + Interceptor (PreToolUse / PostToolUse)"]
    EN["Async Enrichment Pool (DNS + HTTP)"]
    LP["LLM Failover Pool (llmpool/)"]
    EX["Skills · MCP Servers · Custom Tools · Notifier · Report"]
  end

  UI <-->|HTTP / SSE| API
  API --> MGR --> ENG
  API --> MA
  API --> GO
  ENG --> PL
  ENG --> WK
  ENG --> RT
  PL & WK & MA & GO --> LP
  PL & WK & MA & GO --> PG
  WK --> GD
  WK -->|HTTP/HTTPS via proxy env| PX --> TR
  WK -->|Bind proof| EV
  EN -->|DNS/HTTP| PG
  EN -->|HTTP probes| PX
  PL & WK & MA -.-> EX
  PL & WK & MA -.-> TX
```

---

## 2. Startup & Runtime Lifecycle (`cmd/artex/main.go`)

When `./artex` (normally supervised by `start.sh` / `start.bat`) boots:

1. **Log Capture**: `server.StartLogCapture()` tees backend logs into an in-memory/DB sink so the `/logs` UI page streams startup and runtime logs live.
2. **Self-Update Bootstrap**: `selfupdate.Bootstrap()` checks for staged binaries (`artex.new`) or boot-crash counters; if a swap is required, it returns exit code `selfupdate.ExitRestart` (`75`) so `start.sh` relaunches the new binary. After `selfupdate.SettleDelay`, `selfupdate.Settle()` marks the build healthy.
3. **Configuration & Stores (`server.NewManager`)**:
   - Reads `config.json` or `ARTEX_PG_DSN` and opens PostgreSQL (`db/`).
   - Idempotently applies `db/schema.sql` on every startup (`CREATE TABLE IF NOT EXISTS`, `ADD COLUMN`, indexes).
   - Seeds built-in agents, prompts (`agent_prompts`), built-in domain tools (`tools` table via `agent.BuiltinToolSeeds()`), and built-in intercept rules (`intercept_rules`).
   - Starts the embedded MITM Traffic Proxy on `-proxy` (default `127.0.0.1:8788`).
   - Starts the async Asset Enrichment pool (`enrich.Engine`).
   - Initializes the LLM failover pool (`llmpool.Pool`) and `intercept.Interceptor`.
4. **HTTP + SSE Server (`server.New`)**:
   - Listens on `-addr` (default `127.0.0.1:8787`), serving both the embedded Next.js UI and `/api/*` REST + SSE endpoints.
5. **Graceful Shutdown**: `SIGINT`/`SIGTERM` cancels a root context with `agent.AbortShutdown` so in-flight agents record the exact shutdown cause and cleanly release resources.

---

## 3. The Dual-Graph Data Model (`db/`)

ARTEX's core architectural decision is separating **what exists** from **what has been tested** into two PostgreSQL-backed graphs linked by anchors.

### 3.1 Asset Graph (Global, Cross-Task Ground Truth)
Tables: `companies`, `company_scope`, `assets`, `task_scope`, `task_asset_links`.

- Represents discovered infrastructure in a strict hierarchy:
  `root_domain` → `subdomain` → `ip` → `service` → `app` → `endpoint`
- Agents only submit raw discoveries via `insert_assets`. The `db/assets.go` layer **programmatically normalizes URLs/hosts, computes deduplication keys, and wires parent-child edges**.
- `task_scope` defines the authorization boundary and coverage denominator for a task (e.g., a specific subdomain or CIDR).
- `db/asset_dsl.go` provides a query DSL so agents can filter assets by domain, port, status code, fingerprint, or untested status (`list_assets`, `list_untested_assets`).

### 3.2 Exploration Graph (Per-Task Reasoning & Lineage)
Tables: `explorations`, `exploration_nodes`, `exploration_edges`, `exploration_anchors`, `task_constraints`, `activity`, `findings`.

- **Nodes (`exploration_nodes`)**:
  - `goal`: A verifiable final objective decomposed from the user's request.
  - `intent`: A single discrete unit of work dispatched by the Planner into the frontier queue (`open` → `running` → `done` / `blocked` / `exhausted` / `stopped` / `paused`).
  - `fact`: Concrete technical knowledge discovered by a Worker (tech stack, auth mechanism, parameters, credentials, anomalies).
  - `finding`: A confirmed vulnerability linked to the `findings` table.
  - `hint`: Human guidance injected via chat (`MainAgent`).
  - `digest`: A compressed summary node created by the cold-node compactor (`agent/coldgraph.go`).
- **Edges (`exploration_edges`)**: Directed `From → To` causal edges:
  - `spawns` (`goal → intent`)
  - `yields` (`intent → fact`)
  - `derived_from` (`fact → intent`)
  - `proves` (`intent/fact → finding` or `finding → goal`)
  - `covers` (`digest → member nodes`, filtered out from causal graph traversals)
- **Anchors (`exploration_anchors`)**: Many-to-many `(node_id, asset_id)` links connecting Exploration Graph nodes to Asset Graph nodes. This powers the **Asset Coverage Map** and lets the Planner query `list_untested_assets`.

```mermaid
flowchart LR
  subgraph EG["Exploration Graph (Per-Task)"]
    direction TB
    G["goal"]
    I1["intent #1 (Recon)"]
    F1["fact (JWT + /api/orders)"]
    I2["intent #2 (Test IDOR)"]
    FD["finding (Confirmed IDOR)"]
    G -->|spawns| I1
    I1 -->|yields| F1
    F1 -->|derived_from| I2
    I2 -->|proves| FD
  end

  subgraph AG["Asset Graph (Global)"]
    direction TB
    RD["root_domain: example.com"]
    SD["subdomain: shop.example.com"]
    SV["service: https:443"]
    EP["endpoint: /api/orders/{id}"]
    RD --> SD --> SV --> EP
  end

  I1 -. anchor .-> SD
  F1 -. anchor .-> SV
  I2 -. anchor .-> EP
  FD -. anchor .-> EP
```

---

## 4. Event-Driven Execution Engine (`server/engine.go`)

Each running task owns a dedicated `taskRuntime` in `Engine` consisting of:
- **1 `plannerLoop` goroutine**
- **`N` `workerLoop` goroutines** (configurable in System Settings; default `3`, named `work#1`, `work#2`, `work#3`)
- **1 optional Deadline Coordinator** (when the task has a wall-clock timeout, handling graceful draining and a final settlement round)

### 4.1 `plannerLoop` (Event-Driven + Heartbeat Backstop)
1. **Wake Triggers**: The planner sleeps on two channels:
   - `t.notify` (**edge trigger**): Fired whenever a worker finishes an intent, reports a finding, gets killed, or when a user resumes/injects a hint.
   - `heartbeat.C` (**periodic backstop**, minimum/default 600s): Prevents deadlocks and lets the planner supervise long-running workers (`steer_work` / `kill_work`).
2. **Debounce Coalescing**: Upon waking, `plannerLoop` drains burst notifications over `e.debounce` so rapid concurrent worker write-backs coalesce into a single planning round.
3. **Guards & Goalless Mode**:
   - Skips execution if LLM is unconfigured, task is paused, deleting, terminal (`done`/`failed`), or settling.
   - If a task has **no open goals** (manual direct-dispatch mode), the planner does not run at all; the engine simply waits for all active intents to drain and marks the task `done`.
4. **Planning Round (`planner.Plan`)**:
   - Emits a `kind="round"` separator to `activity` (streamed over SSE to the UI).
   - Passes drained trigger events + prefetched graph overview/scope to the Planner LLM.
   - If the Planner confirms all goals are met (`prove_goal`), the engine persists task status as `done` and calls `cancelExec(t.ID, agent.AbortGoalMet)` to cleanly stop any still-running workers.

### 4.2 `workerLoop` (Concurrent Intent Execution)
1. Polls the task's frontier (`t.Store`) for an `open` intent and atomically claims it (`open → running`).
2. Creates a per-work cancellable context (`workExecution`) so either the Planner or the UI can pause, cancel, or steer a single intent without pausing the whole task.
3. Invokes `worker.Execute(...)`.
4. **Transient Error Retries**: If a worker exits with `harness.ReasonModelError` (provider/stream jitter not already handled by the task failover router), the engine retries up to `modelErrorRetries` (`2`) times with backoff (`3s`).
5. **Mid-Run Steering (`steerBox`)**: If the Planner or MainAgent calls `steer_work(intent_id, msg)`, the message is queued in `e.steerBox[intentID]`. Before the worker's next tool call, a `PreToolUse` hook drains the message and returns it to the model so it adjusts course without killing its session.
6. Upon completion, the worker marks the intent `done` (or `blocked`/`stopped`) and triggers `t.Notify()`, waking the Planner for the next round.

```mermaid
sequenceDiagram
  autonumber
  participant EV as Graph Change / Debounce
  participant P as plannerLoop (1x)
  participant Q as Frontier (PostgreSQL)
  participant W as workerLoop (Nx)
  participant G as Guard / Intercept
  participant PX as MITM Proxy (:8788)
  participant DB as Dual Graph + Activity

  EV-->>P: Wake up (coalesced)
  P->>DB: Read graph_overview, untested assets, shared todolist
  P->>Q: add_intent (0..N intents with asset_ids)
  W->>Q: Atomically claim 1 open intent
  W->>DB: Load anchored asset metadata & constraints
  loop Agent Tool-Calling Turns
    W->>G: PreToolUse (check rules / ask human / check steerBox)
    G-->>W: allow / block / steering message
    W->>PX: Execute Bash (curl/nmap/scripts) or WebFetch
    PX-->>W: Live HTTP response (logged to SQLite + Blobs)
    W->>G: PostToolUse (classify 403/WAF/429 blocks)
  end
  W->>DB: insert_assets / record_fact / report_finding + activity trace
  DB-->>EV: Mutation fires t.Notify()
  EV-->>P: Next planning round
```

---

## 5. Agent Roles, Tools & Autonomy Mechanisms (`agent/`)

### 5.1 Agent Types & Responsibilities

| Agent | File | Role | Key Domain Tools |
| :--- | :--- | :--- | :--- |
| **Goals** | `agent/goals.go` | Runs once at task start. Extracts explicit allow/deny operational constraints, minimal asset scope, and verifiable final goals. | `set_constraints`, `add_task_scope`, `set_goals` |
| **Planner** | `agent/planner.go` | Sole strategist and intent producer. Evaluates graph state, manages multi-step attack chains via a per-task persistent `TodoStore`, and verifies goals. | `graph_overview`, `list_goals`, `list_facts`, `list_findings`, `list_assets`, `list_untested_assets`, `add_intent`, `prove_goal`, `steer_work`, `kill_work`, `expand_digest`, `search_all_worker_traces`, `get_worker_trace` |
| **Worker** | `agent/worker.go` | Stateless-per-intent executor. Claims 1 intent, runs shell/HTTP/skill/MCP tools within `runTimeout`, writes back facts/assets/findings, and stops. | `Bash`, `Read/Write/Edit`, `WebFetch`, `insert_assets`, `list_assets`, `record_fact`, `report_finding`, `list_findings`, `search_all_worker_traces`, `get_worker_trace`, `node_detail`, plus Traffic/MCP/Custom tools |
| **MainAgent** | `agent/mainagent.go` | Human-in-the-loop chat operator. Inspects live progress, answers user questions, injects hints/goals/constraints, or steers active workers. | `graph_overview`, `add_hint`, `add_intent`, `steer_work`, `set_goals`, `set_constraints`, `insert_assets`, `add_company_scope` |
| **Retester** | `agent/retester.go` | Isolated verification agent triggered manually from Findings to check whether a reported vulnerability is `Fixed`, `Still Reproducible`, or `Inconclusive`. | Bound verification tools + finding context |

### 5.2 Runtime Tool Catalog & Overrides (`agent/toolcatalog.go` & `server/orchestration.go`)
- Built-in domain tools are seeded into the PostgreSQL `tools` table on startup.
- At runtime, `ToolResolve` filters tools per agent key, overlays DB-edited descriptions/parameter defaults via `DecorateTool`, and merges host tools (Traffic query tools, Cross-Task Orchestration tools, Custom Tools, and MCP server tools).
- Custom tools marked `deferred` omit their full schemas from the initial prompt and are loaded on demand to save context tokens.

### 5.3 Cross-Worker Trace Exchange
Workers operate in isolated sessions (`exp<id>-worker-i<intentID>`), but every step is persisted to the `activity` table. To prevent duplicate probing:
- `search_all_worker_traces(q)` performs keyword search across **other** workers' execution traces in the same task (automatically excluding the caller's own intent).
- `get_worker_trace(intent_id, step_ids)` fetches full request/response outputs or script results from an earlier worker (e.g., reusing a JWT or CSRF token discovered by a sibling worker).

### 5.4 Planner Shared Todolist (Multi-Step Attack Chains)
Because each `planner.Plan()` call is a fresh LLM session, the Planner holds an in-memory `todos map[int64]*actool.TodoStore` keyed by `exploration_id`. This allows the Planner to:
1. Plan a dependent multi-stage chain once (e.g., *1. Find injection → 2. Dump credentials → 3. Admin login → 4. RCE*).
2. Dispatch only Step 1 in Round 1.
3. Wait for Step 1's `fact` node to appear before dispatching Step 2 in Round 2, preventing parallel chaos.

### 5.5 Cold-Node Graph Compaction (`agent/coldgraph.go`, `agent/compaction.go`)
Long scans accumulate hundreds of exploration nodes, which would overflow the Planner's context window. ARTEX solves this with **cold-node digestion**:
- Nodes that are not ancestors of any live intent (`open` / `running` / `paused`) and remain inactive for `R = 6` consecutive planner rounds are marked **cold**.
- Connected cold subgraphs of size `≥ K` (`K = 2`) are folded off the hot path into a single `kind="digest"` summary node linked via `covers` edges.
- The Planner sees the compact digest in `graph_overview`, and can losslessly expand any digest back to its original members using `expand_digest`.

---

## 6. Traffic Proxy, Evidence & Enrichment

### 6.1 Embedded MITM Traffic Proxy (`traffic/traffic.go`)
- Runs `go-mitmproxy` on `:8788` with a locally generated CA certificate (`data/traffic/_ca/`).
- Workers' `Bash` environments and `WebFetch` clients are automatically configured with proxy environment variables and the CA cert path so all target HTTP/HTTPS traffic flows through the proxy.
- **Storage**:
  - Metadata & headers in a sidecar SQLite database (`data/traffic/_index/`).
  - Bodies `≤ 256 KB` stored inline; larger bodies spilled to content-addressed SHA-256 blobs (`data/traffic/_blobs/`) with an `8 KB` inline preview.
  - Full-text search via SQLite **FTS5 trigram** index (`ex_fts`), enabling arbitrary substring matching (e.g., searching `"ssw0r"` finds `"P@ssw0rd"`) and CJK text.

### 6.2 Immutable Finding Evidence (`evidence/store.go`)
- Raw traffic logs are disposable/rotatable, so when a vulnerability is confirmed, traffic exchanges are snapshotted into `traffic_evidence_snapshots` / `finding_traffic_bindings` (PostgreSQL) with bodies durably copied (`fsync` + SHA-256 verified) into `data/evidence/blobs/<hash[:2]>/<hash>.bin`.

### 6.3 Async Non-AI Enrichment (`enrich/enrich.go`)
- When new domains or web assets enter the Asset Graph, `enrich.Engine` runs a background pool (default 4 goroutines, 5-minute per-asset cooldown):
  - **DNS Resolution** (`dnsx`): Resolves `A`, `AAAA`, `CNAME` records and auto-creates IP/resolution links.
  - **HTTP Probing**: Probes web assets **through the recording proxy** to capture status codes, titles, and HTTP attributes directly into the Asset Graph.

---

## 7. Safety Boundary: Guard & Intercept (`guard/`, `intercept/`)

Every agent tool call passes through `guard.Guard`'s `norma/hook` registry:

1. **`PreToolUse` Hook (`guard/guard.go`)**:
   - Audits shell commands (`Bash`, `shell_open`, `shell_send`).
   - Evaluates `intercept.Interceptor` rules (loaded from `intercept_rules`, `asset_intercept_rules`, `task_intercept_rules`) in priority order (string or compiled regex):
     - **`allow`**: Permits immediately and logs the audit entry.
     - **`deny`**: Blocks immediately and returns a `[ARTEX Platform Policy - Not Target Defense]` message—explicitly telling the LLM it is a platform rule, **not** a target WAF, so the agent pivots instead of trying to evade it.
     - **`ask`**: Pauses the tool call, inserts an `intercept_pending` record, streams an approval card to the UI, and blocks on a per-request channel until the operator approves/denies via `/api/intercept/pending/{id}/decide` (or times out).
   - If no static rule matches and the optional **LLM Fallback Judge** is enabled, `Interceptor.Judge()` evaluates risk dynamically.
2. **`PostToolUse` Hook (`guard/guard.go`)**:
   - Inspects `Bash` outputs for WAF/block patterns (`403`, `forbidden`, `waf`, `rate limit`, `429`, `captcha`, `denied`) and tracks failure-attribution counters (`ok` / `blocked` / `error`) so strategy can adapt.

---

## 8. LLM Failover Pool (`llmpool/`) & Reporting (`report/`)

- **LLM Failover Pool (`llmpool/pool.go`, `llmpool/health.go`)**:
  - Wraps multiple configured `llm_profiles` (Anthropic/OpenAI-compatible) into a single `llm.Provider` ordered by `Rank` (active profile first, then priority descending; equal-priority profiles round-robin).
  - Automatically skips profiles whose `WindowTokens` is too small for the request or whose health state is degraded.
  - **Safe Failover Rule**: Fails over to the next profile only **before** the first stream event is emitted (covering `401`, `402`, `429`, `5xx`), preventing duplicated or corrupted partial tool calls.
- **Reporting & Retesting (`report/report.go`, `agent/retester.go`)**:
  - `report.Markdown()` aggregates confirmed `finding` nodes sorted by severity (`critical → high → medium → low`), asset counts, and PoC evidence into a deliverable Markdown report.
  - Any finding can be independently verified later via a **Vulnerability Retest** session (`retester` agent), which updates finding disposition to `Fixed` upon confirmed remediation without re-running the full scan.

---

## 9. Concrete End-to-End Walkthrough

**Target**: `https://shop.example.com`  
**User Prompt**: *"Find high-impact web vulnerabilities on `https://shop.example.com`. Do not brute-force passwords."*

1. **Task Creation & Goal Decomposition (`agent/goals.go`)**:
   - Registers constraint (`type=deny`): *"Do not brute-force passwords on shop.example.com."*
   - Registers minimal scope (`add_task_scope`): `kind=subdomain, value=shop.example.com`.
   - Creates `goal` node: *"Identify and verify high-impact web vulnerabilities on shop.example.com."*
2. **Engine Startup (`server/engine.go`)**:
   - Spawns `1 plannerLoop` + `3 workerLoops` (`work#1`..`work#3`) and kicks `t.Notify()`.
3. **Round 1 — Reconnaissance**:
   - **Planner** wakes up, sees `shop.example.com` is untested, and dispatches **Intent #1** (*"Map endpoints, auth flow, and tech stack on `shop.example.com`"*).
   - **`work#1`** claims Intent #1, runs `curl`/JS inspection via `Bash` through the **MITM Proxy (`:8788`)**, passes **Guard** checks, and calls:
     - `insert_assets`: adds `/api/login`, `/api/orders/{id}`, `/api/profile`.
     - `record_fact`: *"Express API using JWT Bearer auth; `/api/orders/{id}` uses sequential integers."*
   - **`enrich.Engine`** asynchronously resolves DNS and probes the new endpoints.
   - `work#1` finishes → fires `t.Notify()`.
4. **Round 2 — Parallel Exploitation**:
   - **Planner** wakes up, updates its **shared todolist**, and dispatches:
     - **Intent #2** (anchored to `/api/login`): *"Obtain a valid user JWT and inspect token security."*
     - **Intent #3** (anchored to `/api/orders/{id}`): *"Test broken object-level authorization (IDOR) on `/api/orders/{id}`."*
   - **`work#2`** registers/logs into a test account and records the JWT in its trace.
   - **`work#3`** calls `search_all_worker_traces("Bearer")` to pull the JWT from `work#2`'s trace, then sends `GET /api/orders/1001` and `GET /api/orders/1002` through the **MITM Proxy**.
5. **Confirmation & Completion**:
   - **`work#3`** receives `200 OK` with another user's order data, calls `report_finding` (anchoring the finding to `/api/orders/{id}`), and binds the recorded HTTP exchange into `evidence/`.
   - **Planner** wakes up, reviews coverage via `list_untested_assets`, verifies the goal is satisfied, and calls `prove_goal`.
   - **Engine** marks the task `done`, cancels remaining in-flight workers with `AbortGoalMet`, and makes the Markdown report + traffic evidence available in the UI.
