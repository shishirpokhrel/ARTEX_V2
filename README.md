<div align="center">

# ARTEX

AI Autonomous Penetration Testing System (Go Backend + Next.js Frontend)


🌐 **Live Demo**: [https://artex-demo.vercel.app/](https://artex-demo.vercel.app/)

</div>

---

## Screenshots

> For the full interactive experience, see the [Live Demo](https://artex-demo.vercel.app/).

| Dashboard (Overview / Token Usage / Activity Stream) | Task List |
| :---: | :---: |
| ![Dashboard](screenshots/dashboard.png) | ![Tasks](screenshots/tasks.png) |

| Task Execution (Sessions / Tool Calls) | Exploration Graph |
| :---: | :---: |
| ![Execution](screenshots/sessions.png) | ![Exploration Graph](screenshots/graph.png) |

| Findings | Assets |
| :---: | :---: |
| ![Findings](screenshots/findings.png) | ![Assets](screenshots/assets.png) |

| Asset Coverage Map (Force-Directed Layout · Tested Highlights · Collapsible Nodes) |
| :---: |
| ![Asset Coverage Map](screenshots/assets_test.png) |

| Traffic Recording | Human-in-the-Loop Chat |
| :---: | :---: |
| ![Traffic](screenshots/traffic.png) | ![Chat](screenshots/chat.png) |

| Agent Management | LLM Configuration |
| :---: | :---: |
| ![Agents](screenshots/agents.png) | ![LLM](screenshots/llm.png) |

| Intercept & Approval | Backend Logs |
| :---: | :---: |
| ![Intercept](screenshots/intercept.png) | ![Logs](screenshots/logs.png) |


---

## Approval Record Details

Both the global "Approval Records", per-task "Intercept & Approval", and approval cards in chat support expanding to view details. The display structure references [AegisHook's approval detail component](https://github.com/RuoJi6/AegisHook/blob/main/web/src/components/CallDetail.vue) while following ARTEX's components and theme:


## Asset Sync (ScopeSentry)

Supports syncing asset data directly from [ScopeSentry](https://github.com/Autumn-27/ScopeSentry) to avoid duplicate collection:

- On the "**Asset Sync**" page, enter your ScopeSentry URL and API Key to connect the data source;
- Select targets and asset types to sync by **Project** or **Task** (Domain / Subdomain / IP / Port / Site / Endpoint...);
- Import in one click and merge by company asset scope directly into ARTEX's Asset Graph for agent exploration.

---

## Installation

> Requires **PostgreSQL**. Exploration requires an **LLM** (`ANTHROPIC_API_KEY` or `OPENAI_API_KEY`, which can also be configured in the UI).

### Method 1: One-Click Install Script (Recommended)

```bash
git clone https://github.com/Hinln/ARTEX.git
cd ARTEX
./install.sh
```

The script checks/automatically installs Docker -> lets you choose **1) Full Docker** or **2) Local Build & Run**:

- **1) Full Docker**: Enter a Postgres password (or press Enter for a random one) -> automatically writes `.env` -> `docker compose up -d`.
- **2) Local Run**: Choose database (connect to existing / spin up via Docker) -> generates `config.json` -> builds embedded single binary with `go` -> starts the server.

Once installed, open **http://localhost:8787** (visit `/setup` on first launch to set the admin password).

### Method 2: Docker Compose (Manual)

```bash
git clone https://github.com/Hinln/ARTEX.git
cd ARTEX
cp .env.example .env          # Set POSTGRES_PASSWORD, optional ANTHROPIC_API_KEY
docker compose up -d          # Pull autumn27/artex image + postgres
# -> http://localhost:8787
```

The image already includes common tools (ripgrep/curl/vim/npm/nmap...); `./skills` and `./data` are persisted via bind mounts.

For remote MCP in System Settings, choose `http` (Streamable HTTP) or `sse` (legacy SSE).
Legacy SSE servers typically use `GET /sse` to establish the event stream and receive JSON-RPC requests via the `/message?sessionId=...` endpoint returned by the server; when configuring, set the URL to `/sse` and provide headers as `Authorization=Bearer <token>`.

### Method 3: Pre-compiled Binary (Releases)

Download the zip archive for your platform from [Releases](https://github.com/Hinln/ARTEX/releases) and extract it to get `artex` + `start.sh` (`start.bat` on Windows) + `skills/` + `config.example.json`:

```bash
cp config.example.json config.json   # Configure database connection
./start.sh                           # -> http://localhost:8787
```

> Use `start.sh` / `start.bat` to start instead of running `./artex` directly. It acts as a supervisor script that decides whether to restart based on exit code after the process exits, and **the UI [One-Click Update](#method-1-ui-one-click-update-recommended) relies on it to swap binaries**. If you run `./artex` directly, it will not restart after an update.
> Run in background: `nohup ./start.sh >artex.log 2>&1 &`.

### Method 4: Build Single Binary from Source

```bash
# 1) Static export frontend
cd web && npm ci && npm run build:static && cd ..
# 2) Copy into embed directory
cp -r web/out server/webui/dist
# 3) Build (-tags embedui embeds the frontend)
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

### Method 5: Build Cross-Platform Release Archives

`build.sh` builds and embeds the frontend first, strips debug symbols using the Go linker, and packages the release files into zip archives. Release mode builds zip packages for Linux amd64/arm64, macOS amd64/arm64, and Windows amd64 by default:

```bash
./build.sh --release
# Output: dist/artex-0.3.3-*.zip
```

UPX self-extracting binaries may be incompatible with some Linux kernels, virtualization environments, or security policies, so it is disabled by default. Use `ARTEX_TARGETS` to customize targets; when you have verified compatibility on the target runtime environment, you can pass `--upx` explicitly to shrink the binary further:

```bash
ARTEX_TARGETS=linux/amd64,windows/amd64 ./build.sh --release
./build.sh --target linux/amd64 --upx
```

---

## Upgrading

> Upgrades only replace the binary without touching data: the Postgres volume `pgdata`, `./data` (`jwt.key` / SQLite, etc.), and `./skills` are all preserved. **No manual database migration is needed** -- `artex` idempotently re-runs `schema.sql` on every startup (including `ADD COLUMN` / `CREATE INDEX IF NOT EXISTS`), i.e., "restart to migrate". Backing up `./data` and the database before upgrading is still recommended.

### Private Release Update Source for This Repository

UI one-click updates always check and download releases from [Hinln/ARTEX Releases](https://github.com/Hinln/ARTEX/releases). Cloning or pulling source via Git also uses `Hinln/ARTEX`; the original project's Go module path remains unchanged.

This is a private repository. Please set `ARTEX_UPDATE_GITHUB_TOKEN` for the backend process running ARTEX; the token only needs **Contents: read** permission on this repository. The backend uses this token to query Releases and download assets; it is never sent to the browser and must never be committed to Git.

```bash
# Securely export ARTEX_UPDATE_GITHUB_TOKEN in the current shell or service environment first
./start.sh
```

When starting locally directly, `start.sh` does not automatically load `.env`; the variable must be exported into the process environment. For Docker Compose deployments, you can set it in your untracked `.env` file and recreate the `artex` container; the image must contain the updated code from this branch, as older images will not switch update sources automatically.

A published non-draft, non-prerelease Release with `artex-<version>-<os>-<arch>.zip` and `SHA256SUMS` attached must exist in this repository before the UI offers an installable update. Having only source code in the repository is not sufficient for online upgrades. The existing Release workflow generates these assets when pushing a `v*` tag.

### Method 1: UI One-Click Update (Recommended)

In **System Settings** (sidebar "System Settings" -> `/system/settings`), under the **Version & Updates** card, you can check and install new versions directly without logging into the server.

After clicking "Update": downloads the release package for the current platform -> verifies against the Release's `SHA256SUMS` -> smoke-tests the new binary with `-h` -> stages as `artex.new` -> exits the process so `start.sh` / `start.bat` restarts and swaps in the new binary. The page automatically waits for the new version to come online and refreshes.

- **Failures never leave a broken binary**: if verification or smoke testing fails, the staged file is discarded and the current version keeps running; if the new binary fails to start 3 times in a row after swapping, it automatically rolls back to `artex.old` (keeping the failed one as `artex.failed` for troubleshooting).
- **Roll back anytime**: the previous version is kept as `artex.old`, and the card provides a "Roll Back to Previous Version" button. Note that the database schema is not rolled back.
- **Updating interrupts running tasks** -- updating triggers a restart, so perform updates when idle.
- **Disabled for dev builds**: disabled when the version is `dev` or has a `git describe` suffix, preventing official releases from overwriting locally debugged binaries.
- **Docker swaps only the binary, not the image**: toolchains inside the image (such as Playwright / nmap) are not upgraded, and recreating the container with `docker compose up -d` reverts to the version baked into the image. To upgrade the image as well, run `docker compose pull artex && docker compose up -d artex`.
- If a proxy is needed to access GitHub, configure the **Global Proxy** on the same page and the update pipeline will use it. Updates only download from GitHub domains and enforce HTTPS.

### Method 2: One-Click Update Script

```bash
cd ARTEX
./update.sh
```

The script optionally runs `git pull` to fetch the latest code, then lets you choose **1) Docker Update** or **2) Local Build Update** (matching `install.sh`):

- **1) Docker**: Optionally specify a target image tag (press Enter to keep `ARTEX_TAG` from `.env`, defaulting to `latest`) -> `docker compose pull` -> `docker compose up -d` (restarting with the new image automatically migrates the schema).
- **2) Local**: Rebuilds frontend static assets -> recompiles `./artex` (restart the process afterward to apply).

### Method 3: Docker Compose (Manual)

```bash
cd ARTEX
git pull                       # Update compose / scripts (optional)
# Pin a version: set ARTEX_TAG=v0.2.0 in .env; defaults to latest if unset
docker compose pull artex
docker compose up -d artex     # Restart with new image -> auto-migrates schema
docker image prune -f          # Clean up old images (optional)
```

### Method 4: Pre-compiled Binary (Releases)

Download the new release zip from [Releases](https://github.com/Hinln/ARTEX/releases), stop the old process, overwrite `artex` and `skills/` (keeping your `config.json` and `data/`), and restart:

```bash
cp -r <extracted-dir>/skills ./ && cp <extracted-dir>/artex ./
./start.sh
```

### Method 5: Build from Source

```bash
git pull
cd web && npm ci && npm run build:static && cd ..
cp -r web/out server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
# Restart ./start.sh
```

---

## Configuration

**Database** (`config.json`, or override with the `ARTEX_PG_DSN` environment variable):

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

**LLM**: `export ANTHROPIC_API_KEY=sk-...` (or `OPENAI_API_KEY`), or configure it in the UI on the "LLM Configuration" page.
Optional: `ARTEX_LLM_PROVIDER` / `ARTEX_LLM_MODEL` / `ARTEX_LLM_BASE_URL` / `ARTEX_LLM_PROXY`.

**Concurrency**: Number of work agents per task is configured in "System Settings" (default: 3).

**Common flags**: `./start.sh -addr :8787 -proxy :8788` (`-addr` for frontend + API, `-proxy` for traffic recording proxy). The startup script passes arguments straight through to `artex`.

### Reverse Proxy Deployment (HTTPS / Port 443 Only)

Both the frontend and API/SSE are served from the same backend port (default `:8787`), and the live activity stream defaults to the **same origin**, so **there is no need to set `NEXT_PUBLIC_SSE_BASE`**. You only need to expose 443 publicly and keep 8787 on the internal network.

SSE uses long-lived connections with continuous streaming, so the reverse proxy **must disable buffering**; otherwise the browser connects but receives no events (the activity stream spins indefinitely). Nginx example:

```nginx
server {
    listen 443 ssl;
    server_name your.domain.com;
    # ssl_certificate / ssl_certificate_key ...

    location / {
        proxy_pass http://127.0.0.1:8787;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Essential for SSE: disable buffering, long timeout, HTTP/1.1
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 3600s;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
    }
}
```

> Only set `NEXT_PUBLIC_SSE_BASE` at **build time** if SSE must use a different origin from the page (such as a separate subdomain); this variable is baked into the static bundle during `next build` and setting it at container runtime has no effect.

---



## Development

### Manual Vulnerability Retesting

The "Retest" tab in Task Details lets you browse findings for the task with pagination, inspect historical verdicts and evidence, and manually trigger a retest. Once started, it stays on the current tab, displays a spinner icon and "Retesting", and updates the finding status once remediation is confirmed.

Click "Retest" in the action column of any row in the Findings list, or click "Start Retest" in the "Vulnerability Retest" section of Finding Details, fill in optional fixed version, test conditions, or constraints, and the system creates an isolated retest Agent session while keeping you on the current page. This entry point is supported in flat list, grouped-by-task, and asset views; while running, a spinner and "Retesting" are shown, and you can click through to the corresponding session to inspect progress, returning to "Retest" once finished. Retesting does not require restarting the original scan task. Verdicts are classified as "Still Reproducible", "Fixed", or "Inconclusive", with each verdict, evidence, and session link saved in Finding Details.

On first startup, the new backend pre-provisions an editable "Vulnerability Retester" (`retester`) Agent whose prompt, LLM, execution budget, and tools can be configured in Agent Management. It uses its bound LLM by default, or falls back to the globally active configuration if unbound. When a retest session completes successfully with the verdict "Fixed", the system automatically updates the finding disposition status to "Fixed"; running, failed, stopped, or other verdicts leave the original status unchanged. Original evidence and reports are always preserved. You can also manually select "Fixed" from the status dropdown. If a finding is already being retested, the existing session is reused; after stopping, failure, or service restart, a new retest can be triggered.

In this version, retest history is viewed via Finding Details and sessions, and is not yet included in exported vulnerability reports or task archive bundles, nor automatically linked to traffic captures. Demo mode only generates clearly labeled mock records and makes no requests to real targets.

### Running & Testing Locally

```bash
./dev.sh    # Backend (:8787) + Traffic proxy (:8788) + Frontend next dev (:5173) -> http://localhost:5173
```

- Backend: `go run ./cmd/artex` (omitting `-tags embedui` skips embedding the frontend)
- Frontend: `cd web && npm run dev` (`/api` reverse-proxies to the backend, with hot reload)
- Tests: `go test ./...`
- Mock preview (without backend): `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## System Architecture

ARTEX is an **LLM multi-agent autonomous penetration testing system**: a Go monolithic backend (with embedded Next.js frontend) + PostgreSQL, with agent capabilities powered by the [`norma`](https://github.com/Autumn-27/norma) SDK (`agentcore` / `tool` / `permission` / `harness` / `memory` / `transcript`). At its core is a **Dual-Graph Architecture**, supported by two autonomy mechanisms: **process-level information exchange between workers** and **planner multi-round shared todolist for stable attack chains**.

### Overall Layering

```mermaid
flowchart TB
  subgraph FE["Frontend Next.js (go:embed single binary)"]
    UI["Dashboard · Tasks · Assets · Coverage Map · Traffic · Workspace · System Settings"]
  end
  subgraph SRV["server (Go net/http)"]
    API["REST /api/* · JWT Auth · SSE"]
    ENG["engine scheduling loop"]
    MGR["Manager: Task / Engine / Store lifecycle"]
  end
  subgraph AG["agent (norma SDK)"]
    GO["goals: goal decomposition + scope extraction"]
    PL["planner: strategist (sole intent producer)"]
    WK["worker: executor xN"]
    MA["mainagent: human-in-the-loop"]
  end
  subgraph DB["PostgreSQL"]
    AGRAPH["Asset Graph: assets / companies / task_scope"]
    EGRAPH["Exploration Graph: exploration_nodes / anchors / activity"]
  end
  subgraph SUB["Supporting Subsystems"]
    PROXY["Traffic Recording Proxy: MITM + CA audit trail"]
    GUARD["guard / intercept: tool approval gate"]
    ENR["enrich: async DNS / HTTP enrichment"]
    EXT["MCP · skills · memory · report"]
  end

  UI -->|HTTP| API
  API --> MGR --> ENG
  ENG --> PL
  ENG --> WK
  API --> MA
  API --> GO
  PL --> DB
  WK --> DB
  MA --> DB
  GO --> DB
  WK -->|"Full Bash / HTTP trace"| PROXY
  WK --> GUARD
  WK --> ENR
  PL -.-> EXT
  WK -.-> EXT
  MA -.-> EXT
```

| Layer | Responsibility |
| --- | --- |
| **Frontend** | Next.js static export embedded via `go:embed` into a single binary; visualizes Tasks / Assets / Exploration Chains / Coverage Map, plus human-in-the-loop chat |
| **server** | `net/http` routing + JWT auth + SSE; `Manager` manages the lifecycle of tasks, engines, and DB stores |
| **engine** | One `plannerLoop` + N worker goroutines per task; intent claiming, timeout / pause / drain |
| **agent** | goals / planner / worker / mainagent; `ToolSet` exposes both graphs as LLM tools |
| **db** | Postgres persistence (pgx) for both graphs; schema embedded via `go:embed` for idempotent table creation on every startup |
| **Support** | Recording MITM proxy, approval gate, async enrichment, MCP / skills / memory / reports |

### Dual-Graph Architecture: Exploration Graph + Asset Graph

The system separates "**what the objective is**" from "**how much has been tested**" into two independent graphs connected via anchors:

- **Asset Graph (globally shared)**: A cross-task single source of truth for assets. Nodes are `root_domain / subdomain / ip / service / app / endpoint` belonging to a company; parent-child relationships (`domain -> subdomain -> service -> endpoint`) and deduplication keys are computed programmatically while agents submit only raw discoveries.
- **Exploration Graph (per-task)**: The reasoning and progression trail of a single task. Nodes are `goal / intent / fact / finding / hint`, linked by edges such as `spawns / derived_from / yields / proves` into **lineage chains** that answer "which direction was derived from which facts and what did it produce".
- **Linked via anchors**: `exploration_anchors(node_id, asset_id)` anchors intents, facts, and findings to specific assets -- making it possible both to see which assets an exploration direction targets and to trace back from an asset which intents tested it and what facts were discovered in the current task. This also powers **asset test coverage** and the **Asset Coverage Map** (in-scope assets + tested highlights).

```mermaid
flowchart LR
  subgraph EG["Exploration Graph (per-task · progression chain)"]
    direction TB
    G["goal"]
    I1["intent A"]
    F1["fact"]
    I2["intent B"]
    FD["finding"]
    G -->|spawns| I1
    I1 -->|yields| F1
    F1 -->|derived_from| I2
    I2 -->|proves| FD
  end
  subgraph AG["Asset Graph (globally shared · source of truth)"]
    direction TB
    RD["root_domain"]
    SD["subdomain"]
    SV["service"]
    EP["endpoint"]
    RD --> SD --> SV --> EP
  end
  I1 -. anchor .-> SD
  F1 -. anchor .-> SV
  I2 -. anchor .-> EP
  FD -. anchor .-> EP
```

> Division of responsibilities: **planner** reads the Exploration Graph state, evaluates goals, and dispatches **intents** to the frontier only when uncovered directions exist; **worker** claims **one intent**, executes with real tools, writes new assets/facts/findings back to both graphs, and stops. The Asset Graph holds shared ground truth, while the Exploration Graph tracks per-task progression.

### Engine & Intent Lifecycle (Closed Exploration Loop)

The engine runs an **event-driven** closed loop: any graph mutation wakes the planner, the planner dispatches intents, workers claim and execute intents and write back results, and write-backs trigger the next round -- until the goal is proven (`prove_goal`).

```mermaid
sequenceDiagram
  autonumber
  participant EV as Graph Change Debounce
  participant P as planner
  participant FR as frontier Intent Queue
  participant W as worker
  participant PX as Recording Proxy
  participant DB as Dual Graph + activity

  EV-->>P: Wake up
  P->>DB: Read state (prefetched graph_overview + coverage/scope)
  P->>FR: Dispatch 0..N intents (with asset_ids)
  Note over P,FR: Most wakeups dispatch 0 -- stops when no new direction exists
  W->>FR: claimNext claims one intent
  W->>DB: Fetch initial raw asset data for intent asset_ids
  W->>PX: Execute with real tools (Kali / Bash / HTTP)
  PX-->>W: Response (full trace + CA verification)
  W->>DB: Write back fact / asset / finding + per-step activity
  DB-->>EV: Graph change
  EV-->>P: Wake up again (closed loop)
```

### Process-Level Information Exchange Between Workers

During deep exploration, many valuable observations (a specific error message, a response snippet, a hidden parameter) appear inside a worker's **execution trace** even if never recorded as formal facts. To avoid duplicated effort and let workers along the chain build on each other's work, workers can **search execution traces across works**:

- `search_all_worker_traces(q)`: searches by keyword across **other works' execution traces in the same task** (automatically excluding steps of the caller's own intent), returning matches with `intent_id`;
- `list_worker_traces` / `get_worker_trace(intent_id, step_ids=[...])`: first list which works have run, then fetch the full content of specific steps from a work for fine-grained context exchange.

This lets subsequent workers reuse observations from earlier executions even before corresponding facts exist on the Exploration Graph -- **information flows between workers at execution-trace granularity** while preserving isolation boundaries (each worker still executes only its assigned intent).

```mermaid
flowchart LR
  WA["worker A (intent #12)"] -->|"per-step activity"| ACT[("Exploration Graph · activity trace store")]
  WB["worker B (intent #34)"] -->|"per-step activity"| ACT
  WC["worker C (intent #56)"] ==>|"1) search_all_worker_traces(q)"| ACT
  ACT ==>|"2) Match steps from A/B (excluding self)"| WC
  WC ==>|"3) get_worker_trace(id, step_ids)"| ACT
  ACT ==>|"4) Return full step content"| WC
```

### Planner Multi-Round Shared Todolist -> Stable Attack Chains

Real attack chains are often **multi-step dependent sequences** (e.g., find injection point -> obtain credentials -> lateral movement -> privilege escalation); dispatching all steps in parallel at once would cause chaos. The planner therefore maintains a **per-task, cross-wakeup shared planning todolist**:

- The planner is event-driven -- waking whenever the graph changes, yet **each wakeup is a fresh session**; the shared todolist lets it **record a serial exploit chain once** and **dispatch intents step by step by dependency** across subsequent rounds rather than expanding the entire chain upfront in one round;
- Each round only dispatches intents for next steps whose "prerequisites are complete and required facts already exist", updating the checklist as progress is made (marking steps satisfied by facts as done).

```mermaid
flowchart TB
  subgraph TODO["Shared todolist (per-task · persistent across wakeups)"]
    direction LR
    T1["1 Injection Point [Done]"]
    T2["2 Harvest Creds [In Progress]"]
    T3["3 Lateral Move [Blocked]"]
    T4["4 PrivEsc [Blocked]"]
    T1 -.prereq met.-> T2 -.-> T3 -.-> T4
  end
  R1["Round 1 wakeup: dispatch intent 1"] --> T1
  R2["Round 2 (1 yields fact): dispatch intent 2"] --> T2
  R3["Round 3 (2 yields fact): dispatch intent 3"] --> T3
```

As a result, attack chains advance **reliably, without duplication, and in the right order** even under an event-driven, stateless-session architecture -- this is the key to ARTEX autonomously completing multi-step exploitation chains.

---

## Community

Scan the QR code to follow the WeChat Official Account **SecSentry** and send a direct message to join the community group.

<div align="center">

<img src="screenshots/wx.png" alt="WeChat Official Account SecSentry" width="480" />

</div>

---
## References

https://github.com/oritera/Cairn


## License & Disclaimer

### Open Source License

This project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)**; full terms are in the [LICENSE](LICENSE) file at the repository root.

This means anyone is free to use, modify, and distribute this project, provided that **derivative works are also open-sourced under AGPL-3.0**; in particular, **if you modify this project and make it available to users over a network (e.g., deploying it as an online service), you must also provide those users with the complete corresponding source code**.

> ⚠️ **Important Notice**: The open-source license itself does not restrict software usage purposes. The following "Usage Restrictions" and "Disclaimer" are additional terms and formal statements from the authors to users and must be strictly observed.

**ARTEX is strictly intended for personal study, code research, and local technical validation. It must not be used to conduct actual testing against any live system or website.**

### Permitted Use

- Permitted solely for **reading, learning, and researching the source code of this project**, and validating technical concepts in **isolated local environments**;
- Intended for non-offensive purposes such as personal learning, academic research, and code review.

### Prohibited Activities

- **Strictly prohibited from using this tool to scan, probe, exploit, or attack any website, online service, or networked system** (regardless of authorization or asset ownership);
- Strictly prohibited from using this tool in any real-world penetration testing, offensive/defensive engagements, or production environments;
- Strictly prohibited from using this tool for unauthorized intrusion, data theft, extortion, denial of service, or any destructive or criminal activities;
- Strictly prohibited from using this tool in violation of any laws or regulations in your jurisdiction.

### Compliance Responsibility

Users must independently comply with all applicable laws and regulations regarding cybersecurity, data protection, and computer crimes in their jurisdiction (in Mainland China, including but not limited to the Cybersecurity Law, Data Security Law, Personal Information Protection Law, and related judicial interpretations). **All legal liability and consequences arising from the use of this tool are borne solely by the user.**

### Disclaimer

This project is provided "AS IS" without warranty of any kind, express or implied. The authors and contributors shall not be liable for any direct or indirect damages, data loss, system damage, or legal disputes resulting from the use of this tool (whether used properly or improperly). **By downloading, installing, or using this project, you acknowledge that you have read, understood, and agreed to all of the above terms.**
