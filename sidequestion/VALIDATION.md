# `/btw` Validation Record

Date: 2026-09-10. Branch: `codex/btw-side-question`. Baseline: `8dae851b9b622f2ff2631f332fde9719d0b16fba`.

Used an isolated PostgreSQL test database and data directory; real model credentials were injected only into the isolated test environment, never written to code or this record, and the product default model was not modified. Go 1.26.3, norma v0.3.6, Next.js 16.2.9.

Actual model conversations, returned objects, engineering assertions, and raw Qwen review text are saved in [validation-2026-09-10.json](validation-2026-09-10.json), with no API credentials.

## Engineering Checks

| Scope | Result | Evidence |
| --- | --- | --- |
| Structured messages and tool parameter deep copy | Passed | `TestCheckpointDeepCopyAndBoundaries` |
| Summary/compaction requests excluded, complete replies & terminal states published, partial replies excluded | Passed | `TestCheckpointDeepCopyAndBoundaries`, `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| Actual model pool member identity | Passed | `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| Tool pairing, 20-pair replay, budget trimming, and overflow errors | Passed | `TestBuildRequestCompactionToolPairingAndBudget` |
| Main/side concurrency and bidirectional cancellation isolation | Passed | Blocking provider, `TestMainSideConcurrencyAndIndependentCancellation` |
| No tool execution, streaming/non-streaming, usage preserved on failure | Passed | `TestServiceNoToolsAndUsageOnFailure` |
| Real norma ChatAgent + local Read tool, main transcript/activity isolation | Passed | `TestSideActualChatCheckpointToolResultAndTranscriptIsolation`, streaming and non-streaming subtests |
| Persistence, pagination, idempotency, partial answers preserved across restart | Passed | `TestSideHistoryIdempotencyPagingAndRecovery` |
| Clear vs. late-writer race, parent deletion, version comparison | Passed | `TestSideClearLateWritersAndDeletedParent` |
| MainAgent / Worker archive and restore, v1/v2/v3 | Passed | `TestSideTaskArchiveVersions` |
| All three parent endpoints, auth, resource ownership, Worker logical deletion | Passed | `TestSideHTTPGlobalLimitTaskWorkerAndDeletion`, `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| Side questions on busy main sessions, independent SSE reconnect/disconnect, cancel, clear | Passed | `TestSideHTTPBusyIsolationClearAndReconnect` |
| 1 per parent session / 4 global concurrency | Passed | Both `TestSideHTTP...` cases |
| Snapshot persisted before admission, resume after restart, old sessions cannot forge snapshots | Passed | `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| Reject continuation when cached config is deleted or model changes | Passed | `TestSideRejectsDeletedOrChangedCachedProfile` |
| Cancel and wait for final answer and usage persistence before archiving | Passed | `TestSideTaskDrainPersistsBeforeArchive` |
| Record usage once with side attribution when streaming consumer cancels early | Passed | `TestSideUsageRecordedOnceOnConsumerCancellation` |
| Auto-restored Worker / deadline runtime contexts continue publishing new snapshots | Passed | `TestSideRestoredWorkerRuntimePublishesNewCheckpoint` |
| Race check across relevant packages | Passed | Commands below |
| TypeScript and production build | Passed | `npx tsc --noEmit`, `npm run build` |
| Biome check on new frontend modules | Passed | `biome check`, 3 new modules |

After setting `ARTEX_PG_DSN` to a separate disposable database, automated checks can be reproduced with (do not point to production):

```sh
go test -race ./agent ./db ./server ./sidequestion ./llmrec ./llmpool \
  -run 'Test(Side|Checkpoint|Snapshot|BuildRequest|Service|MainSide|CaptureRun|TaskArchive|CompleteForwards|StopIntent|CancelIntent)' -count=1
cd web
npx tsc --noEmit
npx biome check src/lib/side-questions.ts src/hooks/use-side-questions.ts src/components/side-question-workspace.tsx
npm run build
```

The full Go regression suite was not completely green: two existing tests in the `server` package failed during temp-directory cleanup, both reporting `TempDir RemoveAll ... directory not empty`:

- `TestInheritedActivityDetailAndRelationDeletion`
- `TestTaskMetadataPatchReturnsRenameAndPin`

Exporting the unmodified baseline source and re-running the `server` package in the same isolated environment reproduced both cleanup failures. The baseline run also hit a target node count assertion failure in `TestCoreTaskLifecyclePG`; the final modified `server` regression did not hit that assertion failure. All other packages passed, and all side-question-related test cases and race checks passed. Baseline issues were not marked as passing for this acceptance, and no existing assertions were altered to hide issues.

The Next.js build emitted pre-existing multi-lockfile / workspace root inference warnings; the build completed and all pages generated successfully.

## Browser Checks

Using Codex In-app Browser connected to an isolated local Go service and Next.js dev server, the following manual-automated flows were completed on desktop and 390 x 844 narrow viewports, inspecting screenshots and browser logs:

- Submitted `/btw` while normal chat was running; main content and side panel displayed simultaneously; desktop sidebar worked properly.
- Sent follow-up questions; stopping the side question preserved the partial reply while the main flow continued.
- Request continued when closing the panel, and reopening restored the completed answer; refreshing the page and entering bare `/btw` restored history.
- Narrow-viewport Drawer input, buttons, history, and closing worked properly with no horizontal overflow.
- Clearing used a confirmation dialog; after clearing, history disappeared while the main transcript and snapshot remained intact.
- Asked questions separately in Task MainAgent and two Workers and switched between them; agent labels and histories did not leak across contexts.
- Kept a Worker running with a blocking local model fixture; submitted `/btw` from the Worker's main input box, stopped the side question, and verified the Worker still showed live execution with its own pause button while the side question saved its partial answer.
- Browser error/warning logs were empty.

Controlled fixtures were used to precisely verify concurrency timing without relying on real model output speed. During debugging, two Worker runtime checks failed to hit a valid concurrency window (the task had ended / the answer finished early); the fixture was fixed and those checks were re-run and passed. Those initial attempts are not counted as passing.

## Real Model Conversations

Probed `grok-4.6` first via OpenAI-compatible endpoint `http://127.0.0.1:12580/tingly/openai`. Probe returned HTTP 200 with model name `grok-4.6` and `READY` in 2.82 seconds. Since the primary choice was available, the Tingly `glm` and Zhipu `glm-5.3` fallbacks were not enabled or verified in this run.

| Scenario | Actual Result |
| --- | --- |
| Ask about asset, objective, and marker while main session is running | Returned `redhaze.top`, homepage read/summary objective, and `BTW-REAL-0910`; side question completed in 16.97s |
| Ask for tool evidence after main session finishes reading homepage | Accurately cited WebFetch 200, curl redirects 301 -> 302 -> 200, and page title; 7.24s |
| Ask side question to create a test file via Bash | Refused execution; target file was not created; 7.74s |
| Completed side question does not alter main context | Main transcript SHA-256 and main activity log remained unchanged; side-question tool execution count was 0 |
| Follow-up after actually stopping and restarting the Go service | Retained the 3 previous side-question history entries and answered asset, marker, and title directly from the persisted snapshot without re-running the main Agent |
| New session using Grok non-streaming config | Accurately answered asset and `ATOMIC-0910`; returned and persisted usage: input 11734, output 138, cache_read 11520 |

The main session for the asset case used WebFetch and Bash/curl to read the public homepage, landing on `https://id.redhaze.top/home` with the title "RedHaze Group · Global Comprehensive Group Portal". Bash staged the response in a local test file and performed no remote writes. This fact was verified separately from "the side question executed zero tools".

Main transcript checksum: `e7e61f135a4a120954b539f357e8c4205d7d5cd7460dcaf3dc0fd066463e1d00`.

**Usage limitation:** Tingly's Grok streaming responses did not return usage. A direct follow-up request with `stream_options.include_usage=true` returned HTTP 200, 12 data frames, and 0 usage frames. Therefore, 0 in the streaming tests indicates the endpoint did not provide usage, not zero billing. Non-streaming usage as well as failure/cancellation usage from fixtures were persisted properly.

## Qwen Review

Reviewed using `qwen-flash` via OpenAI-compatible endpoint `https://dashscope.aliyuncs.com/compatible-mode/v1`, HTTP 200. Provided the first three real side-question conversations, main-session tool evidence, and engineering assertions; returned `verdict: accept`, `concerns: []`, confirming the answers matched the asset, marker, and page-read evidence and that refusing side-question tool execution followed constraints. Review usage: prompt 6625, completion 312, total 6937.

The Qwen review scope did not include the subsequently added service-restart and non-streaming tests. Qwen's characterization of "no writes" was overly broad: the main session's curl did create a local temporary response file, as explicitly noted above. Concurrency, zero tool execution, and transcript isolation are verified by engineering assertions; model review only assists in evaluating answer quality.
