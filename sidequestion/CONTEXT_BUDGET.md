# Side-Question Long Conversations and Context Budget

Fixed on 2026-09-11. The original implementation treated the character length of the request JSON directly as token count and inherited the main task's 32K output reservation, causing normal side questions to be prematurely rejected when HTML, JS, and tool results were large.

## Open-Source Reference Checks

- [Grok CLI side context](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/agent.ts#L739): Extracts snippets from recent user and assistant text, with a ~2000-character budget and up to 400 characters per message. Does not maintain continuous side-question Q&A history on this path.
- [Grok CLI standalone request](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts): Independent cancellation signal; output capped at 2048 tokens when supported by the model; no tools provided.
- [Grok CLI main session compaction](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/compaction.ts): Estimates tokens, preserves recent content, folds new content into the previous summary, and handles cross-turn truncation.
- [OpenCode session compaction](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/compaction.ts): Full request estimation, output/buffer reservation, recent content plus rolling summary, and tool-free summary requests; that implementation defaults to an 8000-token recent budget and a 4096-token summary output limit.
- [OpenCode overflow recovery](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/runner/llm.ts): Attempts overflow recovery only before assistant output begins; the recovered call does not re-enter the same overflow recovery path.

ARTEX adopts the practices of a separate output budget, recent content with rolling summaries, and bounded recovery. It preserves norma v0.3.6's structured messages and tool pairing instead of copying Grok's text-excerpt approach, and does not write OpenCode-style main session compaction events into ARTEX's main transcript.

## Request Budget and Execution

- Messages follow norma's per-content-block UTF-8 byte estimation with a 4/3 safety factor, plus overhead for system prompts, tool schemas, and message framing. This estimate is not an exact model token count.
- Side-question output defaults to at most 8192 tokens and does not exceed the output limit configured on the main request. The service environment variable `ARTEX_BTW_MAX_OUTPUT_TOKENS` can set a limit between 256 and 32768; it does not modify the product's default model or main task parameters.
- The input budget equals the context window minus the output limit and safety margin; unknown windows default to the platform default of 200K. The safety margin is 5% of the window, clamped between 128 and 8192 tokens.
- Completed Q&As are loaded in batches of up to 20 pairs in ascending ordinal order. At most 20 raw pairs are retained, with a token budget of at most 1/4 of the input budget and capped at 16K.
- Excess Q&As are folded into the rolling summary. Summaries include historical attribution and context timestamps; past assistant answers are not treated as new tool evidence, and the latest main snapshot takes precedence on conflicts.
- If the main context still exceeds the budget, only older messages in the side copy are summarized, keeping up to 8K tokens of recent messages; split points never bisect tool calls and their results. An oversized newest group is summarized as a whole.
- Summary inputs are split into UTF-8-safe chunks based on the actual remaining window, with a 2048-token output limit; empty, truncated, tool-calling, or over-budget summaries are not cached. A single side question allows at most 12 summary calls under the same 120-second timeout; reaching the cap fails explicitly rather than looping indefinitely.
- If the model returns a context-overflow error on the first attempt before outputting any text or tool calls, the context is reduced further and retried at most once; if the estimated size does not decrease, recovery stops immediately. Other model errors and partial streamed outputs do not trigger this recovery.
- All recorded usage—including summaries, failed attempts, and cancellations—is accumulated onto the same side-question request. When a provider does not return usage, zero must still be recorded rather than disguising estimates as actual usage.

## Persistence and UI

`side_question_sessions.memory` stores the summary of older Q&As, the covered ordinal, and the main-context summary cached by snapshot identity. `side_question_requests.context_info` stores the preparation phase, actual replayed pair count, summary usage flags, and budget estimates.

Summaries are only saved while the originating request is still running and its clear generation matches; clearing also wipes the cache so late writes cannot resurrect cleared data. New snapshots do not reuse summaries from old snapshots. Summary fields are saved with v3 task archives; restoring older v3 archives missing these fields initializes empty objects, and v1/v2 remain compatible.

POST admits and returns the request first, running preparation and compaction in the background without holding admission locks or database transactions. SSE/history shows preparing, summarizing history, compressing snapshot, and answering phases; compaction failures are persisted as the terminal failed state of that side-question request. The frontend preserves the error and restores the failed question's draft without obscuring the input box with toast notifications; history polling no longer clears submission errors.

## Verification Record

- 19/20/21/50-pair replay, retention of early conclusions across 20 pairs, and summary cache reuse across restarts: automated tests passed.
- Oversized Chinese answers and code contexts, chunked request budgets, tool pairing, snapshot immutability, and new-snapshot cache invalidation: automated tests passed.
- Summary failure/cancellation/truncation/overflow/tool-call handling, clear-race protection, call cap, single overflow recovery, and no-retry on partial streams: automated tests passed.
- Standalone PostgreSQL pagination, restart recovery, v1/v2/v3 archiving, summary cache and budget metadata archive/restore, older v3 missing new fields, and 20 parent sessions sharing 4 concurrency slots: passed.
- Go candidate service build, frontend TypeScript check, Biome check on modified components, and Next.js production build in a separate directory: passed.
- Built-in browser verification using an isolated UI fixture at 1280x720 and 390x844 verified the preparation phases, summary range hints, draft recovery after failure, absence of floating error toasts, zero horizontal overflow, and zero console errors. Temporary fixtures were removed.
- Read-only replay of existing local Worker snapshots passed the new budget check; for example, Worker #3's 293,085-character snapshot is no longer falsely rejected by local character counting. No external model calls were made in this step.
- A real-conversation test sending a private Worker snapshot to Grok was rejected by automated approval review, was not executed, and is not counted as passing.
- On 2026-09-11 at 00:37, the local backend was restarted per user request using the existing database, data directory, and login config. The running binary matches the candidate binary's SHA-256; both the backend and frontend proxy `/api/health` returned healthy.

Verification commands (using an isolated test database only):

```sh
go test -race ./sidequestion ./db ./server -run 'TestSide|TestCheckpoint|TestSnapshot|TestBuildRequest|TestService|TestMainSide|TestTaskArchive' -count=1
go build ./cmd/artex
npx tsc --noEmit
npm run build -- --webpack
```

The frontend production build used a separate copy to avoid overwriting the active preview `.next`. The candidate service binary is at `/private/tmp/artex-btw-budget-candidate`, was copied to `/private/tmp/artex-btw-preview/artex`, and started; the previous binary was backed up as `artex.before-context-budget` in the same directory.
