# Changelog

All notable changes to this project will be documented in this file. The format is based on [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/).

## [Unreleased]

## [0.3.15] - 2026-10-07

### Intercept

#### Added

- **Added built-in intercept rule "Delete Endpoint Paths"**: Previously, built-in HTTP destructive rules only matched the `DELETE` **method**, whereas most applications expose delete endpoints that can be triggered via GET/POST—calls like `curl 'http://t/api/user/delete?id=1'` would actually delete target data. A new `deny` rule now covers `/delete /del /remove /unlink /erase /destroy` (the verb must be followed by a separator, so `/delivery`, `/details`, and `/delta` are not falsely blocked). Existing instances will also receive this rule upon upgrade, and it can be disabled or deleted under "System -> Command Intercept".
- **Separate token usage tracking for model fallback approval**: Approval calls previously had no dedicated usage attribution, leaving their cost to guesswork. They are now metered independently, with a new usage card below the "Model Fallback Approval" toggle under "System -> Command Intercept" showing five cumulative metrics (call count, input, output, cache read, cache write) plus a mini bar chart of daily consumption over the past 30 days.

### Vulnerability Notifications

#### Added

- **Push vulnerability findings to IM**: Added a "System -> Notification Push" page to push scan findings to six channel types: **DingTalk, Feishu, WeCom, Generic Webhook, Telegram, and Email**. Any number of instances can be configured per type, each with independent enable/disable, rate-limit, and filter rules.
- **Real-time and Digest delivery modes**: Real-time mode sends each match immediately; digest mode aggregates findings per the global interval (default 30 minutes) into a single message starting with the new finding count and severity breakdown. To achieve "real-time for high severity, digest for the rest", create two channels with separate configurations.
- **Four-dimensional filtering rules**: Filter by minimum severity, task / asset scope, vulnerability type keyword inclusion and exclusion (exclusion takes precedence), and whether to receive remediation status changes (off by default). Messages include a "View Details" button using the global "Callback Base URL" setting (omitted if left blank).
- **Delivery history and manual resend**: Lists each delivery's status, attempt count, failure reason, and channel, with filters by channel and status; failed items can be resent in one click (resetting the retry count).
- **Masked credential display for channels**: Webhook URLs, signing secrets, Bot Tokens, SMTP passwords, and similar credentials are returned masked with trailing-character hints; submitting the masked value as-is means "unchanged", while clearing the input field deletes that field.

#### Fixed

> This section summarizes the findings of a security audit after the initial feature release; every item was reproduced, fixed, and covered with regression tests.

- **Fixed mask bypass via "changing target URL while keeping credentials" (Critical)**: Config merging previously preserved DB values for any "omitted key", so changing only the URL without mentioning credentials caused the server to silently send real stored credentials to an arbitrary destination. Now, whenever the target URL changes, every credential field must be explicitly specified—either with a new value or explicitly cleared if no longer needed.
- **Fixed zero escaping of untrusted content in Markdown-based channels**: Vulnerability titles and summaries come from model output and asset URLs come from scan results; crafted titles could render as clickable external links in DingTalk / WeCom / Feishu, and Markdown image syntax would trigger client fetches during rendering, leaking reader IPs. Single-line normalization and Markdown metacharacter escaping are now enforced at each channel's rendering boundary rather than in the shared title helper.
- **Fixed SSRF surface on delivery URLs**: Loopback, internal network, and cloud metadata addresses were previously all reachable, and the first 200 bytes of failure response bodies were stored in `last_error` and shown in delivery history, creating a semi-blind read primitive. Protection is now enforced at the **dial stage**, covering DNS rebinding and rejecting cross-host redirects; loopback and link-local addresses require explicitly setting `ARTEX_NOTIFY_ALLOW_LOCAL=1`, while RFC1918 private networks remain allowed (internal self-hosted SMTP relays are common).
- **Fixed push credentials leaking through error messages**: DingTalk's `access_token`, WeCom's `key`, and Telegram's bot token are embedded in URLs, and on delivery failure the full URL leaked into `last_error`, delivery history, server logs, and frontend toast alerts. URLs are now sanitized across all four places to retain only `scheme://host` and the underlying error reason.
- **Fixed silent data loss when a truncated digest message marked the entire batch as delivered**: Truncated vulnerabilities appeared in neither the message nor the failure list, yet delivery history showed success. Packing is now done per **whole item**: only items that fit into the current message are marked sent, while the rest return to the queue for the next batch without consuming retry attempts, and the message header states how many items will continue in the next message.
- **Fixed typos in minimum severity threshold silently disabling the filter**: When `min_severity` had a typo such as `hgih`, the unknown severity mapped to ordinal 0, turning the check into a tautology so users expecting only high-severity alerts received every vulnerability. Write paths now validate the value and list valid options.
- **Fixed `rate_per_min = 0` (unlimited) being unreachable**: The database write layer silently replaced explicit `0` with the default value, leaving operators rate-limited despite disabling throttling. Defaulting was moved to the API layer only when the field is omitted.
- **Fixed digest channels completely bypassing the token bucket**: `rate_per_min` previously had no effect in digest mode. Claimed item counts are now constrained by both the current round's token-bucket quota and an in-memory upper bound.
- **Fixed failure handling using batch-wide max attempt count, penalizing new deliveries alongside old ones**: A single previously retried delivery in a batch caused brand-new deliveries in the same batch to be marked `failed`, permanently dropping new vulnerabilities before they got a single retry. Failure disposition is now decided per item.
- **Fixed deliveries with unparseable snapshots in a digest batch being silently marked as succeeded**: Such items were skipped during rendering yet marked successful along with the batch. They are now explicitly marked failed with a clear reason.
- **Fixed per-channel per-round delivery count potentially exceeding the lease duration**: Under multi-instance deployments, rows whose lease expired could be re-claimed, sent twice, and have their attempt count incremented twice. The per-round cap is now derived from `lease / per-call timeout`, with assertions locking the relationship between these constants.
- **Fixed Telegram truncation potentially splitting an HTML entity**: Truncation previously avoided splitting HTML tags but not entity fragments like `&amp`, which could cause the parser to reject the **entire** message. Both are now avoided.
- **Fixed email channel classifying transient SMTP failures as permanent**: Temporary 4xx rejections such as greylisting `450` should be retried later, but all SMTP errors were previously treated as fatal—causing every push on greylist-enabled servers to fail after the first attempt. Classification now checks the leading digit of the reply code: 4xx is retryable and 5xx is permanent.
- **Fixed submitting nested structures writing mask sentinel literals into the database**: Object fields like `webhook.headers` can only be masked or submitted as a whole; placing the mask sentinel inside the object caused it to be saved as a literal value, silently breaking authentication. Such submissions are now explicitly rejected.

#### Design Notes

- **Single blind INSERT in the finding-write transaction**: `notification_events` is written in the same transaction as the vulnerability, guaranteeing atomic consistency on commit. This INSERT intentionally avoids reading the channels table or running user filter rules, and is wrapped in a `SAVEPOINT`—otherwise a misconfigured filter rule could abort the transaction and prevent high-severity vulnerabilities from being persisted.
- **Lease-based claiming instead of long transactions**: Rows claimed via `FOR UPDATE SKIP LOCKED` are set to `sending` with `next_attempt_at` pushed into the future as a lease, holding no database locks during delivery; rows left behind by a process crash are automatically re-claimed once the lease expires, self-healing without infinite retries.
- **Rate limiting does not consume retry budget**: The current round's quota is computed from the token bucket before claiming that many rows. Reversing the order would charge rate-limited deliveries an attempt count, exhausting the three-retry budget purely on waiting and pushing them into `failed`.

### Test Infrastructure

#### Fixed

- **Fixed permanent asset leftovers caused by cleanup order in company ICP attribution tests**: `defer d.Close()` ran on function return before `t.Cleanup`, causing all cleanup statements to execute against a closed connection while errors were discarded—leaving test assets and companies permanently in the database and causing unrelated asset-count assertions to fail intermittently. Connection closing now also uses `t.Cleanup` (registered first), and cleanup failures are surfaced immediately.

### Traffic

#### Added

- **Traffic list supports content search, path / status code / length filters, and column sorting**: The filter bar now supports filtering by **response content** (via full-text index), **path**, **status code** (exact value or bucket like `2xx`), and **response length range**. Table headers support sorting by time, status code, and response length, with sort preferences saved locally. Two new indexes were added and take effect automatically on upgrade; the Agent tool query contract is unchanged.
- **Added "Clear All" to Traffic list**: Deletes all traffic records in one action (ignoring active filters), cleans up orphaned historical host directories no longer referenced by the index, performs a full compaction, and reports the actual disk space freed. Traffic evidence already bound to vulnerabilities resides in a separate evidence database and is unaffected.

#### Fixed

- **Fixed disk space not being reclaimed after deleting traffic**: The index database was originally created without `auto_vacuum`, so the file never shrank; furthermore, the FTS index used `contentless_delete`, where `DELETE` only wrote tombstones without reclaiming old postings—making the index grow when deleting traffic (in testing, capturing 6 MB of body produced a 16 MB index that remained 16 MB after deleting everything). Newly created index databases now enable `auto_vacuum=incremental`, and each deletion runs background chunked FTS merges and incremental vacuuming to return space to the OS (the same test drops back to 104 KB); locks are released between chunks so traffic recording is never blocked.

> Upgrade note: `auto_vacuum` can only be set at database creation time, so **existing instances' index databases remain in the legacy mode**, where incremental vacuum is a no-op (a startup notice is logged). On upgraded instances, tombstone growth stops immediately, and previously occupied space can be reclaimed once via "Clear All"—which recreates the database in incremental-vacuum mode so subsequent deletions reclaim space automatically.

### LLM

#### Fixed

- **Fixed custom session headers not taking effect on "one-shot LLM call" paths**: Goal decomposition (round 0) and cold-node compaction are one-shot calls without an attached transcript store, so their context lacked a session id and gateways could not read the header—on endpoints like opencode zen that return 400 without the header, this appeared as "round 0 fails while subsequent planner rounds work normally". Both paths now attach a stable exploration-scoped session id, which also properly attributes their token usage to the corresponding exploration (previously unrecorded).

### Tools

#### Fixed

- **Fixed MCP and custom tool output truncation failing and flooding context**: MCP tool outputs previously underwent no truncation at all, while HTTP custom tools received an empty tool context and always used a hardcoded 6,000-character limit instead of the session-configured limit. Both paths now route through `actool.Capture`: truncating to session `MaxOutputChars` (default 30,000) and, when `ToolOutputDir` is configured, spilling full output to disk while keeping only the leading snippet and file pointer in the message.
- **Upgraded `norma` to v0.4.3**: The harness layer uniformly runs `CaptureOnce`, ensuring no tool (including future additions) can overflow context due to a missed truncation hook.

### Deployment

#### Fixed

- **Fixed activity stream connection failure behind a reverse proxy**: The SSE URL previously concatenated `${hostname}:8787` unconditionally; behind a reverse proxy on port 443, the page loaded from `https://<domain>/` while SSE pointed to port 8787 (not publicly exposed), causing endless SSE reconnects. Behavior now branches on `NODE_ENV`: production defaults to same-origin, while only `next dev` keeps `:8787` to bypass Next.js SSE buffering; the `NEXT_PUBLIC_SSE_BASE` override remains available. Added reverse-proxy deployment instructions to the README.

### Findings

#### Fixed

- **Fixed missing scrollbar when the asset list overflows in "By Asset" view**: The outer card only specified `max-height` without a concrete height, preventing percentage height resolution on the scroll viewport—causing long asset lists to either overflow the card or get clipped with no scrollbar. The height cap is now applied directly to the asset tree's native scroll container and adapts to window height.

### Database

#### Fixed

- **Capped connection pool size**: `database/sql` places no upper limit on open connections by default, unconditionally opening new connections whenever none are idle until hitting PostgreSQL's `max_connections` (default 100) and failing. The pool is now capped at 32 connections so excess queries wait for an idle connection—slowing gracefully under heavy load instead of erroring; lower this accordingly if PostgreSQL's `max_connections` has been reduced.
- **Improved connection reuse**: `MaxIdleConns` previously defaulted to 2, causing connections beyond concurrency 2 to be closed after each use and forcing subsequent requests to redo TCP and PostgreSQL auth handshakes. The idle limit now matches the total pool cap, paired with a 30-minute max lifetime and 5-minute idle timeout to naturally cycle out stale connections.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.14] - 2026-09-24

### Task List

#### Added

- **Added "Vulnerabilities" column to the task list**: Displays counts grouped by severity (Critical / High / Medium / Low), color-coded for non-zero buckets so each task's vulnerability scale and distribution are visible at a glance.

#### Changed

- **Narrowed "Description / Goal" columns**: Long text is truncated with ellipsis and shows full content on hover, reducing horizontal space consumed by long descriptions in the table.

### Exploration Graph & Planning Overview

#### Changed

- **Trimmed planning situation overview (`graph_overview`) and capped list sizes**: Recent facts, finished intents, pending intents, cold digests, and confirmed vulnerability details now use a "latest window + total count fallback" pattern, with omitted entries queryable on demand—significantly shrinking per-round LLM context size and preventing context bloat in long tasks (cold regions in linked task overviews are capped likewise).

#### Fixed

- **Eliminated reverse duplicate edges between digests and findings after folding cold nodes in the exploration graph**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.13] - 2026-09-19

### Asset Intercept

#### Added

- **Added global asset intercept rules (blocklist)**: Supports exact and fuzzy matching for domains / IPs / URLs as well as CIDR subnets, with full CRUD and enable/disable controls under "System -> Asset Intercept"; built-in fuzzy block rules for government (`.gov` / `.gov.cn`) and education (`.edu` / `.edu.cn`) sites are included by default.
- **Integrated asset intercept into the execution chain**: Before an Agent dispatches an intent (`add_intent`) or inserts assets (`insert_assets`), target assets are checked against intercept rules—matching intents are not dispatched and matching assets are not inserted, returning the asset details and intercept reason to the Agent.
- **Added task-level block / allow (allowlist) rules**: Independent of global rules and scoped solely to the task, evaluated in "block first, then allow" order—any block match forbids testing; if no block matches and allow rules are configured for the task without any matching, testing is disallowed; if no allow rules are configured, the allowlist is inactive. Configurable at task creation and editable (add/edit/delete/toggle) in the task detail "Overview" tab.
- **Task templates support preset categories and task-level block/allow rules**: Templates can store a task category and a set of task-level rules, which populate the new-task form when applied.

### Action Audit

#### Fixed

- **Tightened model judge output protocol to reduce false allows from truncation**: Lowered the verdict `comment` limit from 500 to 120 characters and enforced "JSON only, no preamble or code fences", preventing verdicts from being truncated by `MaxTokens`, failing to parse, and falling back to fail-open.

### Task Archive

#### Fixed

- **Skip symlinks during archiving instead of failing the entire bundle**: The archive format only supports regular files and directories end-to-end; previously, any symlink in the working directory caused the entire task archive to fail. Symlinks are now skipped with a log entry while remaining files archive normally (without following links or escaping the directory tree).

### Account & Compliance

#### Added

- **Added "Terms of Use and Disclaimer" dialog before login**: Must be checked and accepted before signing in.

### License & Dependencies

#### Changed

- **Adopted the AGPL-3.0 open-source license** and expanded the license and disclaimer sections in the README.
- **Upgraded `norma` to v0.4.1**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.12] - 2026-09-17

### Exploration Timeline Feed

#### Added

- **Added "Exploration Feed" to the task detail page** (#144): Presents task exploration nodes (start / goal / intent / fact / finding / hint / digest) as a chronological stream with type filters, keyword search, ascending/descending order, pagination, and auto-refresh. When on "page 1 sorted newest-first", it enters live mode and refreshes every round; when scrolled or browsing elsewhere, it accumulates unread counts without interrupting reading and offers a one-click "N new events · Jump to latest" banner. Grouped by day so long tasks remain easy to orient across pages.
- **Displayed node IDs on each feed row** (#145) for easy cross-referencing with the exploration graph and locating specific nodes.
- **Expandable feed rows show upstream/downstream links and anchored assets** (#147): Expanding a feed entry reveals upstream ("derived from") and downstream ("produced") relations, with hover popovers showing node cards (type / status / source / timestamp / summary / payload snippet) and listing anchored assets (type badge + identifier). Data is bundled with the feed page request so expanding triggers no extra requests.
- **Feed search supports filtering by node ID** (#150): Beyond content and source, the search box now matches node IDs—enter a plain number or `#41` as shown in the UI to jump straight to that node.

### Intent Management

#### Added

- **Intent deletion supports "Soft Delete / Hard Delete" modes** (#149): Open, running, and paused intents can all be deleted with a required reason; the mode is chosen in the confirmation dialog.
  - **Soft Delete (default)**: Marks the intent as deleted and records the reason in a dedicated field while preserving the intent node, all its outputs, and lineage.
  - **Hard Delete**: Physically removes the intent and any exclusive descendant nodes supported *only* by it (cascading down output / intent edges to leaves) to avoid orphaned data; token accounting for deleted intents is preserved under its original date; shared nodes (referenced by other intents), goals, and task root facts are always preserved, and the dialog previews the estimated cascade node count.

  Both modes notify the planner that "this intent was deleted by the user + reason" so it can replan accordingly.

### Action Audit

#### Added

- **Approval records support filtering by status and decision source** (#139) to quickly locate specific records.

#### Fixed

- **Pending approval requests load independently of history pagination** (#133): Pending requests are no longer affected by history page state and remain fully visible while paging through past records.

### Agent

#### Changed

- **Updated Worker role description to generic cybersecurity platform wording** (#138).

#### Fixed

- **Fixed cold-node compaction never triggering**: Attached the Compactor to task-scoped planners; cold-digest compaction previously never ran because it was unwired and is now restored.

### Chat

#### Added

- **Chat supports `@` mentions for multiple record types with infinite-scroll pagination** (#135).

#### Fixed

- **Constrained long message bubbles inside the session panel** (#137) so oversized messages no longer overflow the chat container.
- **Fixed "missing upload file" error when uploading before a new conversation is created**: The composer now snapshots `FileList` into an array before clearing the file input; previously, draft mode created the session asynchronously first, and by the time upload resumed, the live-bound `FileList` had already been cleared, causing missing file fields and HTTP 400 errors.

### Traffic

#### Fixed

- **Traffic recording proxy now binds to `127.0.0.1` by default** (#129, #130) to avoid exposing an open proxy on other network interfaces by default.

### Web

#### Fixed

- **Fixed missing global header on the static-export task list page**.
- **Added mock linked-traffic data for the demo vulnerability detail page to fix blank-screen crashes**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)
- [@dingpotian](https://github.com/dingpotian)

## [0.3.11] - 2026-09-15

### Action Audit

#### Added

- **Approval records support source navigation** (#125): Clicking "Source" on an approval record jumps back to the exact tool execution that triggered it—opening the original full session, auto-paginating to the target position, expanding the command and output in place, and centering and highlighting it in the scroll viewport while keeping surrounding messages readable (auto-alignment stops if the user scrolls manually). Works across regular chat, task Workers, Planners, and segmented Main Agent sessions via persisted `tool_use_id` and task mappings (with a new scoped call-ID index); explicit errors are shown instead of jumping to the wrong execution if missing, duplicated, or ambiguous, or if the session was deleted / task archived.
- **Added pagination to approval records** (#115).

#### Changed

- **Streamlined model audit input** (#124, #125): Input to model review (the LLM judge used when no rule matches) was distilled into a versioned JSON payload containing only "the current full tool call + explicitly selected brief context + local working directory". Context only takes real user messages (the current user message from chat / task Main Agent); Workers no longer attach intent summaries or inherit context from parent Agents, and Planners / auto-triggered sessions do not fabricate user messages. Task descriptions, goals, operational constraints, global exploration state, past calls, and full Worker intents are omitted—they still drive Agent execution and session audit as before, just not action review. All verdicts must return JSON `decision`/`comment` covering "actual action, consequence if successful, and matched rule"; instructions inside arguments or context cannot alter review policy. The exact input snapshot and fingerprint sent to the model are saved, with legacy snapshots preserved and version-tagged rather than backfilled.

#### Fixed

- **Model verdicts wrapped in code fences are no longer silently allowed** (#126): Previously, verdict JSON wrapped in ``` code fences failed parsing and fell through to the model failure policy, silently allowing execution; code fences are now stripped before parsing, and only genuine parse failures trigger the configured failure policy.

### Agent

#### Added

- **Added experimental `noa` context compaction** (`norma` upgraded to v0.4.0): Experimental toggle in System Settings, off by default. When enabled, `noa` (model-driven context compaction) replaces built-in compaction across Main Agent, Planner, Worker, and Chat; raw pre-compaction transcripts are archived centrally under `<workDir>/noa/<sessionID>/` (not scattered inside per-task directories), keyed globally by session ID. Failures automatically fall back to built-in compaction without interrupting real tasks; the toggle is read once per run so changes affect subsequent runs.

#### Fixed

- **Exploration graph tools return an error instead of panicking on nil outside a task context**: Calling exploration graph tools without a task context now returns an explicit error instead of dereferencing a nil store.

### MCP

#### Added

- **Added support for legacy SSE MCP servers** (#117) for MCP servers that only expose legacy SSE transport.

### Traffic

#### Fixed

- **Port-aware host matching in traffic search** (#114): `traffic_search` now includes port when matching hosts so records on different ports of the same host do not collide.
- **Errors migrating `traffic_search` descriptions no longer abort subsequent reporter migrations**: Individual migration failures are isolated so later migrations still run.

### Web

#### Changed

- **Added divider lines between vulnerability retest options** (#122) for clearer visual separation.

#### Fixed

- **Fixed full-page crash on the demo task detail page**: In mock mode, the task detail "Session" tab fetches `GET /api/tasks/<id>/side-questions` (side-question history), which lacked a mock handler and fell back to the "paths ending in `s` return `[]`" rule—leaving `data.items` as `undefined` and causing `merge()` in the side-question hook to throw `TypeError: t is not iterable` inside a `setItems` updater, which React rethrew during render where the caller's `catch` could not trap it and triggered the error boundary ("This page couldn't load"). The mock handler now returns an empty side-question history, and `sideAPI.history` normalizes non-array `items` to `[]` as defense-in-depth.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.10] - 2026-09-13

### Network

#### Added

- **Added official DeepSeek source for web search**: Reuses the currently active LLM profile. Unlike the other three sources, DeepSeek has no standalone search endpoint—search lives inside its Anthropic-compatible API as a server-side tool (`web_search_20250305`) executed by DeepSeek's servers. Therefore, it **only supports the official DeepSeek endpoint + the `anthropic` protocol** (OpenAI-protocol endpoints reject server-side tools), **consumes an extra model call per search**, **bypasses the search egress proxy**, **is not recorded in traffic logs**, and returns **titles and URLs only** (no snippets; `WebFetch` is needed for full text). The settings page documents these caveats **without blocking validation**—users verify compatibility themselves and can test it live with the "Test Search" button.

### Agent

#### Added

- **Gave Workers cross-work inspection tools**: Added `search_all_worker_traces` (search globally by keyword across execution traces of all works in the current task without needing `intent_id` first) and `get_worker_trace` (list steps for a given work, search within it by keyword, and fetch full step details by `step_id`), allowing reuse of observations from other works that were not written into facts and avoiding duplicated effort.
- **Exposed `node_detail` to Workers**: Paired with the trace tools above so Workers can inspect full node details once they obtain an `intent_id` / node ID.
- **Explicit notifications for `add_hint`-triggered planning rounds**: Previously, adding hints merely folded them into the overview for the planner to notice; now an `add_hint` call records a trigger message ("User added N strategic hints: ...") for the planner (one entry per batch rather than spamming per hint), explicitly informing the planner that the round was triggered by new hints and surfacing their contents directly.

#### Changed

- **Relaxed global overview prompt tone**: Encourages broader exploration and timely reporting of cross-intent leads rather than premature convergence.
- **Refined Worker boundary wording**: Initial blocks do not mean an avenue is exhausted—focus on exhausting bypass techniques within the current intent before drawing conclusions.
- **Removed per-asset `related` parameter from `insert_assets`**: Its sole effect was deciding whether to add the asset to the task scope without persisting anything (re-registering the same asset discarded it, and the UI showed no distinction), forcing the model to make an ephemeral decision.
- **Decoupled test scope (`task_scope`) from the asset coverage toggle**: Auto-scoping in `insert_assets` (`source='auto'`) now runs regardless of whether coverage tracking is enabled, and `add_task_scope` is always available to Planner / task Main Agent / goal decomposer. Scope defines the task's authorization boundary and asset-query filter baseline; the coverage toggle should only control whether coverage metrics are computed against it, not whether scope itself accumulates. Previously, disabling coverage broke both `auto` and `agent` scope writes, leaving only manually added UI rows. `list_untested_assets` remains hidden when coverage is off since it is purely a coverage view.

#### Fixed

- **Fixed cross-task asset leakage** (#59): `list_assets` previously hardcoded task ID `0` and queried the entire shared asset pool directly, leaving the model unable to write scope filters and pulling assets (especially IPs) from unrelated tasks into the current task. It now returns only assets within the test scope (`task_scope`) of the current task and its directly linked tasks, matched by **ownership** rather than literal equality (a root domain in scope matches all subdomains/services/endpoints under it, and a subnet matches hosts/services inside it; direct lookup by ID outside scope is likewise blocked). Non-task contexts (`Auto`/pentest) with no scope still fall back to the full pool. Also fixed a blind spot where direct-IP hosts (such as `http://1.2.3.4/api`) failed to match subnet scopes. The UI "Test Assets" view (filtered by task producer) is unaffected.
- **Fixed Worker cross-work inspection tools being accidentally unbound**: After `search_all_worker_traces` / `get_worker_trace` (and `node_detail`) were added to Worker defaults, an older "trim Worker tool surface" migration unbound them at startup, leaving Workers without access. Removed them from that unbind list and added a one-time backfill to re-bind them on existing databases.
- **Fixed intermittent persistence failure on `/btw` side questions**: Stripped JSONB-unsupported NUL (`\u0000`) escapes before saving side-question checkpoints so content containing them no longer fails to write.

### Triggers

#### Fixed

- **Deduplicated task descriptions/goals per task in merged trigger sessions**: When multiple tasks are merged into one trigger session, repeated descriptions/goals for the same task are no longer concatenated multiple times, preventing context overflow from stacked long goals.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.9] - 2026-09-11

### Agent

#### Added

- Task Main Agent now supports **multiple sessions**: create, switch, and independently reset context for each interactive session.
- Added persistent `/btw` **side questions**: ask follow-up questions without interrupting the main flow; Q&A pairs are persisted across restarts.
- Added `source_task_ids` to `spawn_task`, allowing new tasks to **read-only inherit** assets and findings from source tasks.

#### Changed

- Disabled cross-engagement memory for Workers and narrowed their default tool surface: reading context and cross-work review belong to planning, while Workers focus solely on executing a single intent and writing back results.
- Streamlined default Worker prompts; removed `terminated` and `worker_name` fields from `get_worker_output`; tightened descriptions for `insert_assets` / `list_assets`.

#### Fixed

- Fixed premature termination of works due to **idle thinking-only turns**: Models sometimes spend an entire turn outputting only thinking tokens with neither response text nor tool calls; the harness sees a normal end (`end_turn` with no `tool_use`) and finishes with `completed` and an empty summary—cutting an unfinished intent short as "task completed with no summary". None of the five LLM retry layers caught this: it is not an error (same-provider safe-window retry triggers on stream failure, circuit breaker treats `err == nil` as success, intent rerun only checks `model_error`, and SDK empty-response retry checks whether any event was yielded—which thinking deltas satisfy). The work `Stop` hook now detects these turns and injects a continuation prompt so the model proceeds with the thinking it already produced—intentionally avoiding a "verbatim resend" because thinking-only stalls are typically deterministic artifacts of prompt/context shape rather than transient glitches.
- Reuses the **Empty Response Retries** setting under LLM "Retry & Backoff" (both address "the model finished without substantive output", differing only in predicate and recovery), defaulting to 2 (`-1` disables it and restores the old stop-immediately behavior). This cap applies to the **total** across an intent rather than consecutive turns: the harness already restricts consecutive empty turns to one nudge and refreshes only after a real tool turn, preventing loops like `tool -> idle -> nudge -> tool -> idle` from exhausting the intent budget. Logs `[work <worker> · #<intent>] idle turn... injecting continuation prompt (n/N)`. See `docs/LLM-retry-design.md` §1.1.
- Fixed `/btw` context budget and input layout in long conversations; added fallback side-question request ID generation in non-HTTPS (insecure) contexts.

### Traffic

#### Added

- Vulnerabilities support **attaching multiple traffic evidence items** with ordering, notes, and roles (request / response / supporting evidence).
- Report Agent **automatically links** relevant traffic evidence before writing reports.
- Added an Agent **traffic binding toggle** and completed evidence handoff across Agents.

### Tasks

#### Added

- Added **session-level vulnerability retesting**: Retests run in an isolated Agent session with live run status shown in lists and detail views.

### Intercept

#### Added

- Added **details and execution audit** to approval records: inspect tool request context, model/rule preliminary verdict, execution output, and argument fingerprints.

### Assets

#### Added

- Added **DSL search** for task test assets.

### LLM

#### Fixed

- Fixed connection test omitting custom session headers, which caused opencode zen to return HTTP 400.

### Network

#### Added

- Added **skip TLS certificate verification** option for MCP HTTP transport to support self-signed certificates.

### UI

#### Added

- Session list grouped by Agent with collapse/expand and independent pinning; chat supports filtering by Agent.
- Attack graph renders `digest` compaction nodes and collapses their members.

#### Fixed

- Fixed blank screen caused by out-of-sync login credentials.
- Updated intercept messages to clearly display `[ARTEX Platform Policy - Not Target Defense]` so they are not mistaken for target-side defenses.

### Deployment & Updates

#### Added

- Added **one-click UI updates**: New "Version & Updates" card in System Settings, plus a top-bar indicator when a new release is available. The flow downloads the release archive -> verifies `SHA256SUMS` -> runs a smoke test -> stages -> exits so the supervisor script restarts into the new binary and refreshes the page.
- Added supervisor startup scripts `start.sh` / `start.bat` as the official entrypoints (included in release archives and Docker images; `install.sh` unchanged), restarting based on exit codes and forwarding `SIGTERM` to `artex`. Verification and swap logic live in Go, keeping the scripts minimal.
- Automatic failure fallback: Failed checksum or smoke test discards the update and keeps running the current version; 3 consecutive startup failures on a new version trigger automatic rollback to the previous version. Manual rollback is also available in Settings (note: database schema changes are not rolled back).
- Updates strictly allow GitHub HTTPS URLs with non-configurable release origins; one-click update is disabled in development builds. GitHub API results are cached for 30 minutes to avoid exhausting API rate limits from top-bar checks.

#### Known Limitations

- Under Docker, only the binary is replaced, not the container image: bundled toolchains are not upgraded, and recreating the container reverts to the image's built-in binary—use `docker compose pull artex` when a full image upgrade is needed.
- `skills/` from release archives is not synced automatically, so newly added built-in skills in newer releases will not take effect automatically.
- Updating restarts the service and interrupts running tasks.

### Dependencies

#### Changed

- Upgraded `norma` to v0.3.7.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.8] - 2026-09-09

### LLM

#### Added

- Added a "Retry & Backoff" tab on the LLM page: **retry counts** and **intervals** are configurable across all five retry layers. From inner to outer, a failed model call traverses: connection retry (SDK: pre-stream connection reset / timeout / 429 / 5xx), empty-response retry (SDK: normal completion with zero content, OpenAI format only), same-provider safe-window retry (stream drop replay before delivering any output to caller), pool circuit breaker (cooldown skip after consecutive failures reach threshold), and intent rerun (rerunning the entire intent when a Worker finishes with `model_error`); outer layers run only after inner layers are exhausted. Every layer has two knobs with uniform semantics: blank = default retry count and exponential backoff; setting a count uses that count; setting an interval replaces exponential backoff with a fixed interval; `-1` disables that retry layer. The first three layers are endpoint-scoped and can be overridden per model profile (setting only an interval still inherits the global count); circuit breaker and intent rerun are process-wide and global-only. Changes hot-reload on save without restart. Leaving everything blank preserves existing behavior and upgrades existing DBs byte-for-byte identically (new columns default to 0; missing settings keys use defaults). Connection testing intentionally ignores these settings—it enforces a hard 30s timeout, and stacking user retries would turn working endpoints into timeouts. See `docs/LLM-retry-design.md`.
- Added per-profile custom **session header** (`session_header_key`): when non-empty, every LLM request sends this HTTP header set to the current run's session id (`conv-<id>` for chat, `exp<x>-worker-i<intent>` for Worker, etc.) for gateways that rely on session-id headers for prompt caching or sticky routing. Implemented by reading the session id from request context without modifying `norma`, allowing shared providers to emit distinct header values per session. Includes migration for existing DBs and an input field in the frontend LLM profile modal.

#### Fixed

- Fixed HTTP `23502` error when saving an LLM profile with an empty session header: the column is `NOT NULL DEFAULT ''`, and mistakenly wrapping it in `NULLIF($n,'')` wrote `NULL` and violated the non-null constraint; empty strings are now passed directly.

### Agent

#### Added

- Wall-clock timeout now performs **in-place wrap-up**: powered by `norma` v0.3.6, hitting `MaxDuration` interrupts the active tool and continues running for wrap-up turns on the live context (persisting discoveries + summary with terminal status `timeout`), instead of relying on Worker/Planner's external `maxDur+90s` hard context killing stalled runs as `aborted_tools`. Chat uses the same harness and inherits this behavior; Main Agent has no `MaxDuration` and is unaffected.
- Stall recovery fallback: When Planner wakes on a heartbeat / no-change tick and the graph has zero `open` or `running` intents, its opening prompt switches to a stall alert stating no Workers are running and no directions are queued, requiring at least one non-duplicate new intent (0 intents disallowed).

#### Changed

- Refactored Worker prompts: Moved intent / launch directive / raw anchored-asset JSON into the system prompt so they are rebuilt every turn, never dropped by compaction, and do not depend on preserving the initial transcript user message on resume; slimmed the initial user message down to just the global `overview` (degradable and stale-tolerant). Trade-off: mixing per-intent data into the system prompt sacrifices cross-intent prompt cache reuse in exchange for never losing the intent.
- Streamlined default Planner / Worker prompts and fixed practical edge cases: Planner distinguishes `recent_done` statuses (`blocked`/`exhausted` require checking traces before deciding—neither dead-ends nor blind reruns), treats negative conclusions as "observed/uncertain, not final" and checks `evidence` before accepting them, must emit intents when goals are unmet and no `open`/`running` intents exist (hard floor), and prioritizes depth over breadth; Workers write negative findings only as "observation + tentative reading" leaving final judgment to Planner, and record cross-intent leads in fact summaries for Planner rather than chasing them directly. Reseeding appends the new defaults as new versions and switches to them while preserving user-customized and older versions in history for rollback.
- Narrowed default Work Agent toolset and asset write-back prompts: Workers only execute a single intent and write back results, while reading context and cross-work review belong to planning; removed `list_facts`, `node_detail`, `list_companies`, and cross-work search (`search_all_worker_traces`, `list_worker_traces`, `get_worker_trace`) from Worker defaults, keeping only `list_findings` (dedup before reporting) + `add_finding` / `record_fact` + `insert_assets` / `list_assets`; removed stale prompt field docs conflicting with `insert_assets` schema (`type=tech`/`on_url`/`props`). Includes a one-time migration stripping those bindings from Workers on existing DBs without touching Planner/Main Agent bindings.

### Exploration Graph

#### Added

- **Cold-node compaction (`cold-digest`)**: Folds old, long-inactive intents and facts into `digest` nodes displayed in `graph_overview`, while keeping original nodes permanently and fully restorable by ID (lossless storage, presentation-only compression, reversible folding). Hot/cold status is computed via reverse reachability—any live branch keeps its ancestors hot—with R=6 round hysteresis and connected-component grouping; background compaction (`minor` folds uncovered cold chunks, `major` re-compacts from source to merge fragments) rechecks activity and uses cooldown mutual exclusion so it never hits hot paths or overwrites revived nodes. The overview exposes `cold_digests` and asset-indexed `cold_index`, while `expand_digest` / `expand_index` restore details. Overviews of linked/inherited tasks reuse their own folded views, and `expand_digest` supports read-only cross-task expansion. `expand_digest` / `expand_index` are given only to Planner and Main Agent, not Workers. Includes migration for existing DBs.
- Full `finding_list` output in `graph_overview`: Findings are the highest-value task outputs and typically few per task, so all confirmed findings are included in full in the overview (unlike facts, which only show a recent window), letting Planner/Worker see every confirmed vulnerability each turn without calling `list_findings`. Each entry is condensed to `{id, summary, evidence?, from_intent?, assets?}`, with affected assets rendered directly as readable values (URL / domain / `ip:port`) instead of raw IDs.

#### Changed

- Removed flat `hosts` list from `graph_overview`: Removed the host list from the `coverage` block (which carried up to 500 host strings every turn in wide-scope tasks with limited planning value), retaining only `host_count`—specific hosts can be queried via `list_assets` on demand. Added top-level `done_intents_total` alongside `recent_done_intents` (capped at <=15) so Planner knows during deduplication whether the list was truncated.

### Tools

#### Changed

- Changed default binding of `add_company_scope` from Worker to Planner: Defining corporate asset scope belongs to planning / orchestration / Auto, while Workers only execute exploration. Fresh DBs seed bindings for `mainagent`/`planner`/`auto`, with a one-time migration for existing DBs.
- Bound `list_assets` to Planner by default: Planner now has both `list_assets` (DSL full-pool search) and `list_untested_assets` (untested assets within scope); backfilled once on existing DBs without overwriting user unbindings.

### Tasks

#### Added

- Added "Running Workers" column to the task list: Counts intent nodes with `state='running'` under each task, matching the "Running Workers" metric on the task detail Overview tab (`0` when none are running).

### Network

#### Added

- **Added global egress proxy configuration**: All target traffic can route through a unified global egress proxy (http/https/socks5, supporting `user:pass`). When traffic capture is enabled, it acts as the upstream for the MITM recording proxy (traffic is recorded and then forwarded through the proxy on both intercepted and passthrough paths without leaking source IP); when capture is disabled, it is injected directly into the Agent bash environment and `WebFetch` (`proxyEnv` adds `ALL_PROXY` for socks5). Stored in the `settings` KV table (no migration needed), with a new "Global Proxy" card in System Settings independent of the web search proxy and LLM proxy.

### UI

#### Fixed

- Fixed semantic labels for intent statuses: `exhausted` changed from "Exhausted" to "Budget Exhausted" (step/time budget ran out mid-execution with partial results written back—not that the avenue was fully explored), `blocked` changed from "Blocked" to "Execution Error" (model/API/network retries exhausted before real exploration—not blocked by target/WAF), and added the previously missing `stopped` status label ("Stopped" for user-stopped works).

### Dependencies

#### Changed

- Upgraded `norma` to v0.3.4: Added MCP tool output truncation and disk spill (see `651b961`); subsequent v0.3.6 added wall-clock in-place wrap-up.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.7] - 2026-08-31

### LLM

#### Added

- Added "Max Output Tokens" and selectable request field name to model profiles: Caps tokens generated per reply (sent on every request; `0` default omits the field so the server uses its default). Unlike "Context Window"—which is total model capacity used locally only for compaction thresholds and never sent in requests—the field-name toggle only applies to `openai` (Chat Completions) format: blank (default) sends `max_tokens`, which most compatible gateways expect, whereas OpenAI reasoning models (o-series / GPT-5) only accept `max_completion_tokens` and reject `max_tokens` with `unsupported_parameter`. The other two formats have fixed field names (`max_tokens` for Anthropic, `max_output_tokens` for Responses API), so the toggle is disabled in the UI and cleared on save for non-`openai` formats. Also wired up a previously unconnected path: Planner, Worker, Chat, Main Agent, and Goal Decomposer had never passed max output tokens before (OpenAI omitted it; Anthropic fell back to the SDK's 8192 default). Values now resolve dynamically per turn just like "Streaming" and take effect on the very next turn after failover. Existing DBs preserve prior behavior on upgrade (new columns default to 0 and empty string).
- Clicking "Test" now logs each HTTP attempt's status code and raw gateway response body (truncated to 4 KB) to server logs to help diagnose 401s, quota messages, empty frames, or HTML error pages instead of seeing only a collapsed ok/err in the UI. Logging does not depend on the "LLM Logging" toggle.

#### Changed

- Task LLM profile chains can now be edited in any task state, removing the "running / paused / chain exhausted" restriction: Main Agent chat still uses this chain after a task ends (`done` / `failed` / `timeout`), and previously a broken model on the chain could neither be changed nor interacted with further. Terminal-state blocks were removed in both backend HTTP handlers and DB transactions, and the frontend modal allows editing and saving on finished tasks. Saving on a finished task no longer re-opens quota-blocked intents (those are moved to `open` without a Worker running and no longer qualify for "rerun intent"); resuming execution uses rerun intent or adding a new goal to return the task to running state.

### Agent

#### Changed

- Reworked "Send message to steer a running Worker" to reuse the existing pause/resume + transcript resume mechanism, matching Main Agent chat behavior: Replaces a custom intervention persistence protocol that touched scheduling barriers, resume flows, and over a dozen active-query filters. Messages are now injected via the next turn's input, and the intent runs directly in a dedicated goroutine outside the 3-slot Worker pool on demand; the UI keeps the message box, restores the "Resume Directly" button, and streams via SSE. No DB schema changes. Trade-off: messages live in memory only without crash recovery, and sending a message may transiently exceed task concurrency by one Worker (acceptable for a low-frequency action).

### Tasks

#### Fixed

- Fixed OOM crashes when archiving large tasks: Archiving now streams snapshots instead of loading entire tasks into memory at once. Also closed three recovery gaps on the cold-archive path: modern installations store traffic exclusively in SQLite, and crashing between PostgreSQL commit and SQLite commit previously stranded archived task traffic in hot storage with no recovery path; staging logs are now always written regardless of legacy directories, and a missing `journal.json` is treated as discardable.
- Fixed UI lag with many tasks: Loading conversations and pages exhibited noticeable delays. Optimized queries for task lists, task context, and exploration records, and reduced redundant requests across the frontend Dashboard, Chat, and Task Detail pages.

### Assets

#### Changed

- Removed the "max 256 rules" cap on company asset scopes: Companies entered IP-by-IP or domain-by-domain easily hit that limit and had to be split across multiple companies, even though rule count did not slow scoping down. Removed the cap across frontend, backend, and demo mocks; individual rules remain capped at 1,024 characters with a 2 MiB request body ceiling as a safeguard (roughly 40,000–50,000 rules).

### Skills

#### Fixed

- Fixed `upload failed: zip: unsupported compression` when uploading skill archives: Go's standard library only includes Store and Deflate decompressors, failing on bzip2 and Zstandard archives created by non-default archiver presets. Added pure-Go decompressors for both without external dependencies; for unsupported algorithms (Deflate64 / LZMA / XZ / PPMd, etc.) or encrypted archives, pre-extraction checks now report localized errors naming the offending file, its compression method, and how to re-package it rather than surfacing raw low-level errors.
- Fixed skill filename validation rejecting non-ASCII / Chinese filenames: Path validation previously used a `[A-Za-z0-9-_./]` ASCII allowlist, causing an entire archive to fail with "archive contains illegal path" if any file had a Chinese filename. Switched to a Unicode blocklist: filenames in any language and spaces are allowed, while control characters, invalid UTF-8, zero-width and bidirectional control characters (RLO filename spoofing), `\ % # ? * : " < > |`, `..`, absolute paths, and empty path segments remain rejected, preserving directory traversal protection. Skill names are likewise relaxed—ASCII remains restricted to lowercase letters, digits, and hyphens (per agentskills.io spec), while non-ASCII letters (such as Chinese) are accepted directly as skill names (disallowing spaces, dots, and path separators).
- Fixed garbled filenames or archive rejection for GBK-encoded Windows zip files: Archives created without the UTF-8 flag using GBK filenames are now decoded with a GBK fallback before path validation. Quoted frontmatter skill names (e.g., `name: "..."` with non-ASCII characters) are also parsed properly.

### UI

#### Added

- Added "All Findings" flat table view as the default on the Findings page, switchable with the original "Grouped by Task" view via header tabs: Grouped view required expanding tasks one by one just to scan findings across tasks. The flat table spans all tasks (10/20/50/100 rows per page) with identical behavior—checkbox export, inline expansion for evidence and full report, inline editing of title/category/severity, remediation status updates, deep-dive, and deletion. Both views share stats cards and filter bars, preserve filters on switch, persist active view and filters locally, and sync inline edits across caches while polling only the active view.
- Added "By Asset" view on the Findings page: Left asset tree (Company -> Root Domain / IP -> Subdomain -> Service -> Endpoint; Company tier appears only when assets belong to one) paired with findings for the selected node's entire subtree on the right, sharing the same table and filters. The tree includes only assets with findings, fills in ancestor chains as needed (so findings on deep endpoints still build upper tiers), deduplicates subtree finding counts, and places deleted-asset or unlinked findings into an "Unlinked Assets" bucket. Unlike the other two views, the asset view does not poll every 5 seconds—it refreshes only on view entry, filter changes, inline finding mutations, or clicking the tree's refresh button. Each tree tier displays only its delta relative to its parent (subdomains strip the root domain suffix, services show `https :443`, endpoints show path only), with full values in tooltips and breadcrumbs; excessive node counts drop endpoint/service tiers with a notice while preserving counts on parent tiers.

#### Fixed

- Fixed session logs being squashed and unreadable on mobile session detail views: Collapses the session list on narrow screens to give full width to the log transcript.

### Dependencies

#### Changed

- Upgraded `norma` v0.3.2 -> v0.3.3: Added `Config.MaxTokensField` so OpenAI Chat Completions output limits can send `max_completion_tokens` (required by reasoning models). The two keys are mutually exclusive; default remains `max_tokens`.
- Upgraded `golang.org/x/mod` v0.37.0 -> v0.40.0, resolving two dependency security alerts.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)
- [@begininvoke](https://github.com/begininvoke)

## [0.3.6] - 2026-08-27

### LLM

#### Fixed

- **Fixed "Non-streaming" toggle reverting to "Streaming" after saving and reopening** (#69): The profile list DTO omitted the `streaming` field, so responses never returned it and the frontend fell back to streaming on `undefined`; writes and DB persistence were actually working. Added the field back to the DTO (without `omitempty` so `false` is always serialized).
- **Connection test now verifies an actual model reply and uses the profile's configured mode** (#65): Previously it only checked HTTP status, reporting "Connected" even when the model returned zero output (thinking consumed the budget, safety filter swallowed text, or compatibility layer dropped `content`), conflicting with silent failures in chat; additionally, tests always forced streaming so non-streaming profiles tested a different path. Empty replies now fail the check, successful checks display the model's reply in the toast, and the profile's streaming toggle is honored so "test passes" matches "chat works".

### Agent

#### Changed

- **Added pagination and keyword filtering to `list_facts` to avoid context overflow on large fact sets** (#74): Defaults to returning the latest 20 facts with `limit` (max 100), `before` cursor, and `q` summary keyword filter, returning `{facts, total, has_more, next_before}`; overly long single summaries are truncated by character count (full text remains available via `node_detail`). Worker and Planner prompts were updated for pagination semantics, with a one-time migration refreshing the parameter schema in the tool catalog table (`SeedTool` only inserts initially, otherwise the tool management page would show "No parameters").

### Tools

#### Added

- **Added tool invocation count stats to the "Tool Executions" page** (#72): A toolbar "Stats" button opens a modal showing call count, share percentage, and failure count per tool (sorted descending by count), respecting active task/keyword filters across the full result set rather than just the current page, and fetching lazily when opened.

### Dependencies

#### Changed

- Upgraded `norma` v0.3.1 -> v0.3.2: Fixed silently dropped `reasoning`/`refusal` in OpenAI responses (added `reasoning_text` for Responses API), deduplicated three reasoning field names, added bounded retries for empty responses (zero content blocks), and fixed HTTP 400 errors caused by compaction boundaries splitting tool call/result pairs (also repairing existing orphans already baked into transcripts).

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.5] - 2026-08-25

### LLM

#### Added

- **Per-profile streaming / non-streaming toggle (default streaming)**: Enabled uses SSE streaming; disabled uses true non-streaming (`stream:false`, returning complete JSON in one response), bypassing broken gateway SSE implementations (empty frames, dropped thinking fields) at the cost of live progress and live token counters. Worker, Planner, Main Agent, Chat, and Goals read the active profile dynamically; `llmpool`, `llmrec`, and task runtime provider wrappers all support non-streaming; `llm_profiles` adds a `streaming` column via `ALTER` (default `true` for seamless upgrades).
- **Added OpenAI Responses API format for LLM profiles**: Added a third format `openai-responses` (`POST /v1/responses`) alongside Chat Completions and Anthropic, with `BaseURL` normalization, default model `gpt-5`, idempotent `ALTER` constraint updates on `llm_profiles.format`, and an "OpenAI (Responses API)" dropdown option in the frontend. Upgrades `norma` to v0.3.1 (including `reasoning_content` round-trip fix).
- **Recorded raw HTTP requests/responses for LLM calls**: Captures real wire bodies at the HTTP transport layer, preserving tool schemas, `tool_use` blocks, and raw SSE frames omitted from normalized views; preserves each internal `norma` retry attempt individually; adds `raw_request` / `raw_response` columns to `llm_records` via `ALTER`; adds a "Raw" view toggle and copy buttons for request/response in the recordings detail panel (with `execCommand` fallback for non-HTTPS contexts).

### Chat

#### Changed

- **Switched session list multi-select behind a "Multi-select" toggle**: Per-row checkboxes are hidden by default for a cleaner look, replaced by a "Total N + Multi-select" header control; clicking "Multi-select" enters selection mode (checkboxes, select all, batch delete), "Done" exits and clears selection, and batch delete exits automatically once all deletions succeed (staying in selection mode if any fail for easy retry); single-item rename / pin / delete remain in each row's `⋯` menu.

### UI

#### Changed

- **Improved task management, session actions, and traffic inspection UX** (#57): Persisted task list column sort preferences, switched inline rename to trigger directly from an icon instead of a menu, and refined sheet drawer interactions and traffic inspection details.

#### Fixed

- Worker asset badges now display only domains and IPs and handle empty badges properly.

### Agent

#### Added

- **Added "Quantitative Acceptance Check" to Planner goal evaluation**: When a goal includes measurable acceptance criteria (e.g., X% asset test coverage, N flags captured, specific privilege gained), Planner must check actual values in `graph_overview` (`coverage.pct`, finding counts, etc.) before calling `prove_goal`; if unmet, `prove_goal` is forbidden and intents must be dispatched to close the gap rather than marking `met` as "mostly done". Fixes cases where 100% coverage was required but marked complete at 40%.

#### Changed

- **Rewrote "0 intents this turn" criteria in Planner prompts**: Previously described 0 intents as "the most common and important principle", causing Planners to stop prematurely when goals were unmet and untested surfaces remained. Now 0 intents is valid only in two concrete cases: (1) every conceived direction is already covered by `open`/`running`/`recent_done` intents; or (2) the next step depends on outputs from currently running works that have not finished yet (wait for them to finish and replan when the graph updates). Added an explicit counter-rule not to stop early just because "0 intents is common" while uncovered independent directions or unmet goals remain.
- **Strengthened "evidence threshold for negative conclusions" in Worker prompts**: For negative conclusions that could cause Planner to abandon an entire avenue (e.g., "not injectable / port closed / no login entry"), Workers must first exhaust reasonable techniques within the intent (varying encodings/parameters/paths/methods); if techniques are incomplete or evidence is weak, conclusions must be marked `confidence=inferred` instead of premature `observed` negatives that permanently close off viable paths (early false negatives in a task are particularly hard to self-correct).
- Applied the above Planner / Worker default prompt updates via one-time guarded migrations (`reseedPlannerPrompt` / `reseedWorkerPrompt` with settings flags), appending new versions and activating them while preserving old versions in history for users with custom prompts to roll back if desired.

### Operations

#### Added

- **Added `reset-password.sh` to reset the admin (`ARTEX`) password**: Supports both `local` and `docker` deployments, reading connection details from explicit flags or automatically from `--dsn`/`$ARTEX_PG_DSN`/`config.json`; uses `pgcrypto` inside PostgreSQL to generate a login-compatible bcrypt hash and writes it to `settings.auth.password_hash` without requiring a service restart. Passwords are passed via environment variables (never process `argv`) and escaped against injection.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

## [0.3.4] - 2026-08-24

### UI

#### Added

- Selecting multiple tasks in the task list enables batch category updates, including "Uncategorized" to remove tasks from their current category; updates run in a single transaction, failing only for tasks deleted after selection.

#### Changed

- Changed "Task Category" in new-task creation from a dropdown to a searchable input: typing filters existing categories, pressing Enter (or clicking "Create" in the dropdown) on a new name creates and selects it immediately, and the selection renders as a removable tag; still limited to a single category.

### Chat

#### Fixed

- Fixed messages being blocked with "LLM not configured, cannot chat" when a session had an explicit LLM profile selected but no global active profile was set. Pre-send validation previously checked only the global active profile whereas execution prioritized the session profile; both now share the same resolution logic (session/Agent binding first, global fallback).
- Split "cannot chat" prompts by state: missing any profile prompts to "Add profile", while having profiles without an active one prompts to "Activate one or select a profile for this session" instead of uniformly saying "Not configured".

### Agent

#### Added

- For tasks whose goals are all met, intents dispatched by the Main Agent via `add_intent` can now be picked up directly by Workers and run to completion: Planner no longer runs (tasks without open goals skip planning) so it will not re-evaluate goal completion and cancel newly dispatched intents; once the frontier drains, the task returns to completed. Before dispatching such intents, Main Agent asks the user whether to register them as formal goals, which resumes normal autonomous planning if confirmed.

#### Changed

- When `step_ids` passed to `get_worker_trace` / `get_task_worker_trace` exceed the per-call limit (5), the tool now returns full content for the first 5 steps instead of erroring, including `returned_step_ids`, `omitted_step_ids`, and a `notice` stating which were fetched, which remain, and advising "skip remaining steps if sufficient". Duplicate and invalid IDs are deduplicated and stripped before counting.

#### Fixed

- Task list now sorts by task ID descending (newest first) instead of creation timestamp. Multiple tasks created in the same instant shared identical timestamps, causing unstable ordering across 10-second polling ticks and randomized Go map iteration that made rows swap positions repeatedly.

### Assets

#### Fixed

- Fixed company ownership recalculation crashing on a single dirty row: when `assets.ip` contained a hostname (written by an Agent or asset API), `a.ip::inet` threw `22P02`, rolling back company scope creation/edits and company deletion. Switched to safe casting via `try_inet()`, skipping invalid values rather than aborting the entire query.
- Unparseable `ip` values are no longer silently ignored: saving company scope now explicitly reports how many assets had invalid `ip` values (with specific IDs and values) and warns that they will not be matched by IP/CIDR rules; the same warning is logged server-side for paths without frontend responses (company deletion, `scopesentry` sync, Agent writes).
- Updated task scope IP/CIDR matching to use `try_inet()` as well, replacing the previous character-set regex guard (which let all-hex hostnames like `abc.def` slip through and trigger the same error).

#### Changed

- The `ip` field on `ip`, `service`, and `endpoint` assets no longer accepts hostnames: `insert_assets` and the asset API return per-item errors with `index` and remediation instructions (use `type=subdomain` with `domain`, or resolve A/AAAA records first), allowing Agents to self-correct and retry. Other valid assets in the same batch continue to be persisted normally.

### Contributors

- [@neouks](https://github.com/neouks)

## [0.3.3] - 2026-08-23

### Worker

#### Added

- Running Workers support individual pause, resume, and cancel; pausing preserves intents, facts, and vulnerabilities, while canceling transactionally cleans up the current intent and its direct artifacts after execution exits.
- Added `paused` intent state, execution fences, and named termination reasons to prevent late blackboard writes after pause, cancel, or task deletion.
- Added optional task concurrency cap; new tasks, resumed tasks, vulnerability deep-dives, and queue refills all pass through a persisted FIFO admission path.

#### Changed

- Adjusted default Worker single-run wall-clock limit from 600s to 1200s; timed-out tasks reset their timer on the next real execution after revival.
- Unified real execution states of Worker, Planner, and Main Agent to drive task status badges, fixing cases where tasks displayed "Idle" while Workers were actively running.
- Retained individual Worker session controls and current-session token totals; moved model name display to the right of the current session title.

#### Removed

- Removed Worker multi-select, select-all, and batch pause/resume UI, along with Worker batch-control APIs and mock contracts.
- Removed token badges and tooltips from Worker list rows while keeping the full underlying token ledger and task aggregation APIs.

### LLM

#### Added

- Tasks support ordered LLM profile chains; automatically switches to the next profile upon clear provider quota exhaustion and persists current profile, exhausted state, and error summaries.
- Running and paused tasks support editing the full profile chain, reordering profiles, and manually switching the active profile, taking effect on the next LLM call.
- Auto-switch, manual switch, and full-chain exhaustion emit structured system activities and deduplicated alerts via the task activity stream.
- Added a task role model resolution endpoint that uniformly resolves the profile and model used for the next call by Main Agent, Planner, and Worker.
- Added an optional global LLM Pool supporting configured call order, fallback on specific model failures, health status, cooldown recovery, and manual reset.
- Added an always-on LLM usage ledger aggregating input, output, and cache tokens by task, session, model, and profile.

#### Changed

- Goal Decomposer, Planner, Worker, and Main Agent share the task-level LLM runtime (resolution order below).
- Failover triggers only on explicit quota, balance, or billing errors; ordinary rate limits, auth, network, server, and context errors do not trigger profile switching.
- Redesigned LLM Settings page with a profile card list and right-hand edit drawer, plus Pool round-robin order, priorities, exclusions, health status, and recovery actions.
- Chain exhaustion messages wrap cleanly on narrow screens; active model moved from session list icons to a text badge with full tooltip next to the active session title.
- Updated per-role LLM resolution order within tasks to "Agent binding -> Task profile chain -> Global": roles bound to an explicit model always use it, unbound roles use the task chain, and empty task chains fall back to global.
- Leaving outbound proxy blank now connects directly instead of falling back to `HTTP_PROXY`/`HTTPS_PROXY` environment variables (explicit `ARTEX_LLM_PROXY` still applies); proxy inputs support authenticated `socks5://user:pass@host:port`.

#### Fixed

- Added safe backoff retries on the same provider for transient streaming failures occurring before commit (before any output is emitted), significantly reducing "stopped after one or two tools with no summary and terminal `model_error`"; quota exhaustion, context-too-long, and deterministic 4xx errors skip retries and flow to failover or compaction recovery.

#### Removed

- Removed LLM icon badges from the session list to avoid confusion with Worker status icons.

### UI

#### Added

- Added global task category creation, renaming, deletion, and filtering; categories can be selected directly when creating a task.
- Added global task template CRUD and a right-hand management drawer; new tasks can load preset descriptions/goals or save current inputs as a template.
- New tasks support linking multiple source tasks and multiple company asset scopes; company scopes automatically parse domains, URLs, IPs, CIDRs, ICPs, and company keywords from a single multi-line textarea.
- Task test assets support real-time add and delete with tracked sources (manual, company, inherited, or Agent-discovered); Worker session headers display the current target asset and source summary.
- Findings page groups findings by task with independent per-group pagination, allowing descriptions to be added and high-priority deep-dive intents to be created for vulnerabilities.
- Conversations support rename, pin, unpin, and delete; task list supports batch pause and resume for the current page.
- Switched traffic details and tool execution details to right-hand drawers; completed `Host` headers in HTTP payloads and highlighted request lines, status codes, headers, JSON, and markup bodies.
- Added "Details" and "Pause/Resume" buttons to task list actions; chat send shortcut (`Enter` / `Cmd+Enter`, etc.) is configurable in System Settings; added proxy input to Web Search settings.
- Session header right-hand badge now shows the LLM profile name with the model ID in a hover tooltip; tasks support an optional name with a Name column and search in the task list (falling back to description when empty).
- Skills page displays usage counts, last-used timestamps, and missing dependency stats to pinpoint inactive or uninstalled skills.

#### Changed

- Task titles are now focusable links to details; task assets, company assets, finding task groups, and per-group findings use true server-side pagination, stable sorting, and exact totals.
- New company creation moved to a right-hand drawer with unified multi-line scope input offering live parsing, validation, and type preview.
- Main Agent input box auto-grows, sends on `Enter`, inserts newlines on `Shift+Enter`, and avoids accidental sends during IME composition.
- Unified shared Markdown rendering across Agent previews, task reports, and detail views; standardized delete confirmations, long error display, and mobile drawer widths.
- Task template selector displays and searches by template name while submitting template ID; restored original base font size and standardized app version display to `0.3.3`.
- Task total and current-session token summaries highlight only input, cache-read, and output counts; send button uses a cleaner upward-arrow icon.
- Task overview test scope displays company names instead of IDs.

#### Fixed

- Plain text containing dots is no longer misclassified as an ICP filing number.
- Fixed duplicate React key rendering in the Agent editor variable list caused by name collisions with global runtime variables (e.g., `{{.Now}}`).

#### Removed

- Removed standalone "Enter" button from task cards; clicking the task title navigates to details.
- Removed the Dashboard "New Task" button, company Logo URL input, and finding count badges from the Findings page header and task groups.
- Reverted the 10% global font-size increase and removed Worker checkboxes, model icons, and row-level token stats from the session list.

### Agent

#### Added

- New tasks can directly link multiple existing tasks and read-only inherit goals, facts, vulnerabilities, completed intents, asset scopes, and blackboard context from direct source tasks.
- Blackboard read tools support querying source task nodes, facts, vulnerabilities, and execution traces on demand; inherited nodes carry origin tags and all write tools reject modifying them.
- Company scope tools support domains, URLs, IPs, CIDRs, ICPs, and company keywords; keywords serve only as Agent scope hints without automatic asset ownership matching.
- Vulnerability deep-dive creates a high-priority manual Worker intent in the original task with asset anchors and a `derived_from` edge.
- Added "Goal Management" card in Overview supporting manual viewing, creation, editing, and deletion of goals; adding or editing notifies Planner and revives the task, while deleting hard-deletes the goal node (cascading edges and anchors) without reviving.
- Main Agent receives the `steer_work` tool by default, allowing real-time steering directives to be injected into running Workers without interrupting or losing progress (verifying intent ownership within the task).

#### Changed

- Source task intents do not enter the new task's frontier; new tasks keep independent explorations, execution queues, working directories, and conversation histories.
- Deleting a running intent no longer destroys data: it stops into `stopped`, requires a deletion reason, attaches the reason as a fact on that intent and writes it to payload, and notifies Planner via `cancelled` trigger (preserving intent content and reason).
- Main Agent chat is driven by the server-side activity stream with input restoration on send failure; opening a session scrolls to the bottom and keeps the latest reply visible after lazy detail loading.
- Pausing a task terminates current Main Agent, Planner, and Worker calls, without blocking users from initiating new Main Agent orchestration conversations while paused.
- Cancellation, shutdown, and stream interruptions consistently preserve the true termination reason, generated content, turn count, duration, tokens, and unreturned tool calls.

#### Removed

- Removed optimistic client-side message echoing in Main Agent chat to prevent duplicate messages and cross-session leakage under pauses, failures, or concurrent activity.

### Constraints

#### Added

- Goal decomposition extracts operational constraints (`allow`/`deny`) before decomposing goals, and Main Agent can append constraints at runtime; constraints are injected into Planner and Worker system prompts at highest priority, with anti-bias diversity and breadth exploration explicitly subordinate to constraints.
- Added "Constraint Management" card in Overview along with CRUD APIs; constraint injection scope can be toggled independently for Planner and Worker (both on by default, read per turn and effective immediately). New table `task_constraints` uses `CREATE TABLE IF NOT EXISTS` for automatic creation on existing DBs.

### Intercept

#### Added

- Added model fallback approval alongside regex/string rules in command intercept: when no rule matches, the model performs semantic `ALLOW`/`ASK`/`DENY` evaluation with configurable failure fallback and approval timeout actions; split the Intercept page into "Intercept Rules / Model Settings" tabs and labeled model decisions with the `[Model]` prefix and rationale.

#### Fixed

- Hardened judge output parsing so valid `DENY` decisions are never misclassified as allowed.

### Traffic

#### Changed

- Switched traffic recording to store entire exchanges in SQLite (with large bodies spilled to hash-deduplicated blob buckets) and built a trigram full-text index on text bodies supporting arbitrary substring and CJK search; deletion simplifies to a single SQL transaction, dropping from hours to milliseconds without pausing recording. Added streaming downloads for large bodies and full-text parameters to `traffic_search`; legacy file-tree data requires no migration and remains readable, searchable, and deletable.

### Tasks & Assets

#### Added

- Added "Asset Coverage Tracking" toggle at task creation (on by default): when off, coverage is neither computed nor displayed, the situational graph shows only assets, `task_scope` does not auto-accumulate, and related tools are removed from Planner / Main Agent; company links are unaffected.
- Added `related` flag (default `true`) per asset in `insert_assets`: effective only when coverage tracking is enabled; `false` inserts into the shared asset pool without counting toward the current task's coverage (e.g., incidental neighbor or unrelated assets).
- Unified text recognition across company scopes and task test assets for domains, URLs, IPs, CIDRs, ICPs, and keywords; domains/IPs create or reuse global assets while CIDRs/ICPs/keywords remain task scope context.

### Build

- `build.sh --release` builds Linux amd64/arm64, macOS amd64/arm64, and Windows amd64 in one pass and produces zip release bundles containing `skills/`, sample configs, and README.
- Uses the Go linker to strip debug symbols and generates zip release archives; made UPX explicitly optional to avoid self-extracting ELF segfaults on certain Linux environments.
- Release workflow runs a startup smoke test on the Linux amd64 binary and publishes `SHA256SUMS` alongside release archives.

### Contributors

- [@neouks](https://github.com/neouks)

## [0.3.2] - 2026-08-20

### Added

- New tasks support linking multiple existing tasks for live, read-only inheritance of facts, vulnerabilities, completed intents, asset scopes, and blackboard context from direct source tasks while keeping independent execution queues, working directories, and conversation histories.
- Tasks support ordered LLM profile chains with automatic failover on clear provider quota exhaustion, persisting active profile, exhaustion state, and structured audit activities.
- Running and paused tasks support editing LLM profile chains, reordering profiles, and manually switching active profiles; auto-switch, manual switch, and full-chain exhaustion surface notices on the task detail page.
- Running Workers support pause, resume, and cancel. Pausing preserves blackboard data; canceling transactionally cleans up the intent and its direct facts, vulnerabilities, and execution records after the Worker stops writing.
- Deleting a task optionally cleans up linked assets, traffic, vulnerabilities, and task disk files, protected by deletion barriers, concurrency guards, and auditable deletion counts.
- Added optional task concurrency limits; excess new tasks queue in FIFO order and start automatically as slots free up.
- Added paginated task assets, paginated company assets, task category counts, and paginated intent mock contracts.
- Added `build.sh` single-binary build script supporting static frontend export, embedded assets, cross-platform targets, and build version injection.

### Changed

- Task-level explicit LLM profile chains coexist with the global LLM Pool; explicit chains keep strict quota failover semantics while tasks without explicit chains continue using Agent bindings and global configuration rules.
- Main Agent input box supports auto-growing multiline input (`Enter` to send, `Shift+Enter` for newline) and prevents accidental sends during IME composition.
- Planner, Worker, and Main Agent share the task-level LLM runtime; task chains use the smallest context window among candidate models as a safe compaction threshold.
- Task detail page displays running, idle, and paused states based on real LLM call state; inherited facts, vulnerabilities, intents, asset references, and graph nodes display origin badges and remain read-only.
- Agent previews, task reports, and related detail views use the shared Markdown renderer component.
- LLM model configuration uses cards and drawers, with independent scrolling for the model list inside the drawer.
- Pausing a task no longer blocks Main Agent chat: Main Agent orchestration conversations run independently of task pause state and still accept new messages while paused (pausing only stops the currently active turn).
- Adjusted Worker single-run wall-clock limit from 600s to 1200s.

### Fixed

- Removed optimistic echoing in the Main Agent console in favor of pure server-driven rendering, fixing message scrambling and cross-session bleed on pauses or send failures.
- Opening a Main Agent session scrolls to the bottom by default and displays the full final reply: after lazy-loaded full content expands, the view stays scrolled to the bottom instead of pushing content off-screen.
- Fixed Main Agent sessions continuing to run after pausing a task, and fixed orchestrator Agent pauses failing to stop the Main Agent synchronously.
- Fixed task status badges and action buttons falling out of sync with actual task completion or Planner/Worker/Main Agent execution state.
- Fixed potential late blackboard writes or leftover files from races between Worker cancellation, task deletion, and concurrent writes.
- Fixed broken Markdown previews, long text overflow in delete confirmations, mobile layout widths, and misaligned task detail buttons.
- Added named termination reasons across all Agent cancellation paths; activity details show canceller, terminal state, turn count, duration, token usage, and unreturned tool calls.
- Fixed race where parent context could overwrite named `shutdown` reasons during backend shutdown, and fixed byte-level truncation corrupting multi-byte UTF-8 characters in Chinese activity summaries.
- Fixed cancellation events with partial streamed output losing their true termination reason while preserving content generated prior to cancellation.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

[Unreleased]: https://github.com/Autumn-27/ARTEX/compare/v0.3.10...HEAD
[0.3.10]: https://github.com/Autumn-27/ARTEX/compare/v0.3.9...v0.3.10
[0.3.9]: https://github.com/Autumn-27/ARTEX/compare/v0.3.8...v0.3.9
[0.3.8]: https://github.com/Autumn-27/ARTEX/compare/v0.3.7...v0.3.8
[0.3.7]: https://github.com/Autumn-27/ARTEX/compare/v0.3.6...v0.3.7
[0.3.6]: https://github.com/Autumn-27/ARTEX/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/Autumn-27/ARTEX/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/Autumn-27/ARTEX/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/Autumn-27/ARTEX/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/Autumn-27/ARTEX/compare/v0.3.1...v0.3.2
