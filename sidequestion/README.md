# ARTEX `/btw`

Standard chat, task MainAgent, and the current task's own Workers support independent side questions. Type `/btw <question>` in the main input box to submit, or enter bare `/btw` or click the "Side Question" button to open history. Desktop uses a resizable sidebar; mobile uses a Drawer.

Side-question answers are generated from a snapshot of the agent's context at submission time, supporting streaming display, follow-ups, stopping, and clearing. Closing the panel, refreshing the page, or disconnecting SSE does not cancel the model request. Stopping only affects the current side question; clearing cancels the active side question and deletes side-question history while preserving the main context snapshot.

## Implementation Boundaries

Built with Go, norma v0.3.7, Next.js, and existing Markdown / ResizablePanel / Drawer / AlertDialog components; no norma source code was modified and no new dependencies were added for side questions. Planner, Workers inherited from other tasks, and tool-based subtask promotion are out of scope.

```mermaid
flowchart LR
    A[Main Agent QueryDeps] --> B[Actual Provider Binding]
    B --> C[Immutable Structured Snapshot]
    B --> D[Main Agent Normal Tool Loop]
    C --> E[(PostgreSQL Latest Snapshot)]
    E --> F[Snapshot + Recent Completed Side Q&As + Question]
    F --> G[SideQuestionService Single Provider Request]
    G --> H[(Independent Side History and Usage)]
    H --> I[Accumulated Answer SSE / Side Panel]
```

- `capture.go` marks main-loop requests only in `Options.Deps.CallModel / CallModelSync`. The provider decorator sits inside the concrete model and after outer pool selection, so it records the actual selected model; compaction and summarization requests do not overwrite snapshots.
- Snapshots are published at request start, on complete model replies, and at run termination. In-flight partial replies are not published; tool calls remain paired via norma's `MessagesForAPI`, and tool results enter the snapshot at the next main model request or run termination. Stream aborts preserve the previous valid boundary.
- Snapshots preserve structured messages, system prompts, tool definitions, and generation parameters via JSON deep copy. Model inference holds no snapshot locks or database transactions.
- `SideQuestionService` calls the concrete Provider directly; when necessary, it generates side-question summaries first, and the final answer is only allowed one reduced retry on an initial context-overflow error before any text or tool call is output. It does not create an agent session or connect to tool executors, the main transcript, the activity stream, or the task graph, nor does it go through the task model-failover chain. Tool definitions are kept in the answering request for compatibility with existing structured tool context; summary requests receive no tools. Newly returned tool calls have no execution path.
- Limit of 1 running request per parent session, at most 4 per service process, and a 120-second single-request timeout. Side questions use an independent cancellation context under the service lifecycle.
- Side-question requests store a model config reference and non-sensitive identity metadata; credentials are fetched from the active config at request time. If the config is deleted or identity fields (model, protocol, base URL, etc.) change, the user must run the main Agent first to refresh the snapshot. Tests do not alter the product's default model.

## Persistence and Recovery

`db/schema.sql` automatically creates `side_question_sessions` and `side_question_requests`. The former stores the parent resource, latest snapshot, run ID, version, and clear generation; the latter stores the question, accumulated answer, status, model, snapshot timestamp, usage, event sequence, and pagination ordinal.

Parent session keys use either conversation ID or task ID + exploration ID + intent ID. Workers are not keyed by reusable execution slots.

Snapshots are coalesced per parent session and flushed every 250 ms; the database compares `(run_id, version)` to prevent stale overwrites. Before admitting a side question, the selected snapshot is persisted again. Large in-memory snapshots are released after successful persistence; pending versions are retained on failure. Accumulated answer content is flushed at most every 250 ms as stream events arrive, while terminal states are saved immediately with bounded retries on database errors.

On service startup, leftover `running` requests are marked as `interrupted`, preserving already-persisted partial answers and usage without automatically replaying requests. The most recently persisted context can be used directly for the next question. Old sessions without a snapshot require running the main Agent first rather than reconstructing context from UI activity logs.

Clearing increments the clear generation and deletes requests; conditional updates prevent late callbacks from writing back. Physical parent deletion relies on foreign-key cascades, while Worker logical deletion removes side-question data in the same transaction and rejects subsequent late snapshots. Task archiving blocks new requests first, waits for main flows to stop, and cancels and waits for active side questions to flush; archive format is v3, remaining compatible with v1/v2 archives that lack side-question tables.

Full history is persisted and paginated by ordinal cursor at up to 20 items per page. Model requests replay at most the 20 most recent completed Q&A pairs verbatim while capping replay volume by token budget; older Q&As maintain an independent rolling summary. When the main context exceeds the budget, only the older portion of the side copy is summarized, preserving recent structured tool calls and results. Summarization, preparation progress, and usage share the side question's concurrency, cancellation, and 120-second timeout limits. See [Context Budget and Open-Source References](CONTEXT_BUDGET.md).

## HTTP Contract

The following paths serve as `{parent}`, reusing existing authentication and resource validation:

- `/api/conversations/{id}`
- `/api/tasks/{id}/chat`
- `/api/tasks/{id}/intents/{iid}`

| Request | Response and Behavior |
| --- | --- |
| `GET {parent}/side-questions?before={ordinal}` | `items` sorted newest-to-oldest, separate `current` running state, `snapshot` metadata, and `next_cursor`; cursor `0` indicates the latest page / no next page |
| `POST {parent}/side-questions` | JSON `{ "question": "...", "client_request_id": "UUID" }`; returns 202 with the request object for a new request; returns 200 with the existing object for the same ID and question |
| `DELETE {parent}/side-questions` | Cancels and clears side-question Q&As for the current parent session |
| `GET /api/side-questions/{requestID}/events` | `snapshot` SSE events with incrementing `id` and the full accumulated request object in `data`; emits `cleared` when cleared |
| `POST /api/side-questions/{requestID}/cancel` | Explicit cancellation; terminal state can be read from history or SSE |

Questions are capped at 4000 characters. Missing snapshots, changed model configs, a busy parent session, or idempotency ID conflicts return 409; hitting the global concurrency limit returns 429. Every SSE connection sends the accumulated state first without relying on previously received client chunks. The frontend merges updates by request ID + sequence and discards stale callbacks when switching parent sessions or clearing.

## Verification and References

See [VALIDATION.md](VALIDATION.md) for automated checks, real model runs, and known limitations.

Standalone request design references [Grok CLI side-question.ts (pinned commit)](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts), and execution isolation references [OpenCode (pinned commit)](https://github.com/anomalyco/opencode/tree/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b). ARTEX's context uses norma's structured messages rather than concatenating text from frontend logs.
