"use client";

// Shared components for LLM retry configuration: attempts + interval across five retry layers.
//
// Five layers from inner to outer: Connect (SDK) -> Empty Response (SDK) -> Same-provider Safe Window -> Pool Circuit Breaker -> Intent Rerun.
// The first three layers are tied to the endpoint, so each model profile can override global defaults;
// the outer two are process-wide and only have a single global setting.
//
// All inputs follow the same "blank = unconfigured" semantics, matching backend db.RetryRule:
//   attempts   blank/0 = use built-in default | -1 = disable this retry layer | >0 = use this count
//   interval   blank/0 = use this layer's default exponential backoff | >0 = use this fixed millisecond interval

import * as React from "react";

import { Loader2Icon, SaveIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import type { LLMRetryOverride, LLMRetryPolicy, LLMRetryRule } from "@/lib/types";

export const ZERO_RULE: LLMRetryRule = { attempts: 0, interval_ms: 0 };
export const ZERO_OVERRIDE: LLMRetryOverride = {
  connect: ZERO_RULE,
  empty: ZERO_RULE,
  stream: ZERO_RULE,
};
const ZERO_POLICY: LLMRetryPolicy = {
  ...ZERO_OVERRIDE,
  breaker: ZERO_RULE,
  intent: ZERO_RULE,
};

type LayerMeta = {
  title: string;
  /** Where this retry layer runs and who executes it */
  where: string;
  /** Which errors trigger this layer — down to specific status codes so users don't have to guess */
  trigger: string;
  /** Errors that look similar but do NOT enter this layer, to avoid confusion */
  skips?: string;
  desc: string;
  attemptsLabel: string;
  /** Default attempts when left blank, shown in placeholder */
  defAttempts: number;
  /** Default backoff strategy when interval is left blank, shown in placeholder */
  defInterval: string;
  /** Meaning of setting attempts to -1 */
  offHint: string;
};

export const RETRY_LAYERS = {
  connect: {
    title: "Connect Retry",
    where: "SDK · Before HTTP 200",
    trigger:
      "Failure to connect or before receiving 200: network-level errors (connection reset / read-write timeout / DNS failure) and HTTP 408, 429, 500, 502, 503, 504.",
    skips:
      "Other status codes (400 / 401 / 403 / 404 / 413 / 422, etc.) are deterministic rejections; retrying will fail identically and is propagated immediately.",
    desc: "Re-sends the exact same request. Once streaming begins (HTTP 200 received), mid-stream disconnects are no longer handled by this layer.",
    attemptsLabel: "Attempts",
    defAttempts: 3,
    defInterval: "0.5s→1s→2s exponential (cap 8s)",
    offHint: "-1 = never retry; propagate failure immediately",
  },
  empty: {
    title: "Empty Response Retry",
    where: "SDK · openai format only",
    trigger:
      "HTTP 200 with a normal finish_reason=stop, yet the entire response has zero content blocks—common with empty gateway frames, dropped thinking frames, or sampling glitches.",
    skips:
      "Responses truncated by max_tokens with no content are excluded (increase the output token limit instead; retrying will hit the same wall).",
    desc: "Re-sends the full prompt, which is costly on long contexts—keep the retry count low.",
    attemptsLabel: "Attempts",
    defAttempts: 2,
    defInterval: "0.5s→1s→2s exponential (cap 8s)",
    offHint: "-1 = return empty response as-is",
  },
  stream: {
    title: "Same-Provider Safe-Window Retry",
    where: "Platform · Before any output is delivered",
    trigger:
      "Errors occurring after the stream is established (HTTP 200 received): mid-stream disconnect, provider overloaded, or in-stream 429 / 5xx error events—before a single token has been delivered to the caller.",
    skips:
      "Quota exhaustion (402 / insufficient_quota, handled by pool failover), context too long (413 / context length, handled by compaction), and deterministic rejections (400 / 401 / 403 / 404 / 422) are not retried.",
    desc: "Replays the same request on the same profile. Because no output has been delivered yet, replaying will not duplicate model output or tool execution.",
    attemptsLabel: "Attempts",
    defAttempts: 2,
    defInterval: "0.5s→1s exponential (cap 4s)",
    offHint: "-1 = hand stream drop straight to outer intent rerun",
  },
  breaker: {
    title: "Pool Circuit Breaker",
    where: "Platform · Process-wide, global",
    trigger:
      "Trips when consecutive transient failures (429, 5xx, network errors) reach the threshold; deterministic failures like insufficient balance (402), invalid key (401 / 403), or missing model (404) trip on the first failure regardless of threshold.",
    skips: "Resets to zero on a single success, so occasional blips do not accumulate into a trip.",
    desc: "Once tripped, the profile enters cooldown and is skipped by the pool until recovery. State is persisted in the DB across restarts.",
    attemptsLabel: "Consecutive fails to trip",
    defAttempts: 3,
    defInterval: "1min→5min→30min stepped",
    offHint: "-1 = never trip on transient failures (deterministic failures still trip)",
  },
  intent: {
    title: "Intent Rerun",
    where: "Platform · Process-wide, global",
    trigger:
      "Nothing inside caught it: the worker ends with model_error—either inner retries were exhausted, or the stream broke after already delivering output (unsafe to replay mid-stream, must rerun from scratch).",
    skips:
      "Quota exhaustion is handled by pool failover and not rerun here; yields immediately without waiting through backoff if the task is paused, terminated, or wrapping up.",
    desc: "Re-runs the entire intent from the beginning. As the outermost layer, each rerun multiplies the attempts of all inner layers.",
    attemptsLabel: "Reruns",
    defAttempts: 2,
    defInterval: "Fixed 3s",
    offHint: "-1 = do not rerun; mark the intent as blocked immediately",
  },
} satisfies Record<string, LayerMeta>;

type LayerKey = keyof typeof RETRY_LAYERS;

/** Human-readable milliseconds shown beside the input so users don't have to count zeros. */
function humanMs(ms: number) {
  if (!Number.isFinite(ms) || ms <= 0) return "";
  if (ms < 1000) return `${ms}ms`;
  if (ms < 60_000) return `${Number((ms / 1000).toFixed(2))}s`;
  return `${Number((ms / 60_000).toFixed(2))}min`;
}

/** Controlled numeric input: empty string <-> 0; intermediate states ("-", "1e") stay local without disturbing parent. */
function NumField({
  id,
  value,
  onChange,
  placeholder,
  min,
}: {
  id: string;
  value: number;
  onChange: (n: number) => void;
  placeholder: string;
  min: number;
}) {
  const [text, setText] = React.useState(value === 0 ? "" : String(value));
  // Sync when the parent replaces the entire value set (e.g. loading policy or switching profile);
  // local typing skips this because value already matches the parsed local text.
  React.useEffect(() => {
    const incoming = value === 0 ? "" : String(value);
    setText((cur) => (Number(cur || 0) === value ? cur : incoming));
  }, [value]);
  return (
    <Input
      id={id}
      type="number"
      min={min}
      className="w-28 shrink-0"
      value={text}
      placeholder={placeholder}
      onChange={(e) => {
        setText(e.target.value);
        const n = Number(e.target.value);
        onChange(e.target.value.trim() === "" || !Number.isFinite(n) ? 0 : Math.trunc(n));
      }}
    />
  );
}

/** Two knobs for one retry layer. idPrefix keeps label htmlFor unique when rendered multiple times on a page. */
export function RetryRuleFields({
  layer,
  idPrefix,
  value,
  onChange,
  compact,
}: {
  layer: LayerKey;
  idPrefix: string;
  value: LLMRetryRule;
  onChange: (r: LLMRetryRule) => void;
  /** true = compact mode inside the profile drawer: omit expanded notes and show only the trigger condition */
  compact?: boolean;
}) {
  const meta = RETRY_LAYERS[layer];
  const human = humanMs(value.interval_ms);
  return (
    <div className={compact ? "grid gap-2" : "grid gap-3 rounded-lg border p-3"}>
      <div className="grid gap-0.5">
        <div className="flex flex-wrap items-baseline gap-2">
          <Label className="text-sm">{meta.title}</Label>
          <span className="text-muted-foreground text-xs">{meta.where}</span>
        </div>
        {/* Which errors reach this layer, down to status codes—if a knob seems ignored, the error probably never hits this layer. */}
        <p className="text-muted-foreground text-xs">
          <span className="font-medium text-foreground">Triggers</span>: {meta.trigger}
        </p>
        {!compact && meta.skips && (
          <p className="text-muted-foreground text-xs">
            <span className="font-medium text-foreground">Skipped</span>: {meta.skips}
          </p>
        )}
        {!compact && <p className="text-muted-foreground text-xs">{meta.desc}</p>}
      </div>
      <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
        <div className="flex items-center gap-2">
          <Label htmlFor={`${idPrefix}-${layer}-n`} className="text-muted-foreground text-xs">
            {meta.attemptsLabel}
          </Label>
          <NumField
            id={`${idPrefix}-${layer}-n`}
            min={-1}
            value={value.attempts}
            placeholder={`Default ${meta.defAttempts}`}
            onChange={(n) => onChange({ ...value, attempts: n })}
          />
        </div>
        <div className="flex items-center gap-2">
          <Label htmlFor={`${idPrefix}-${layer}-ms`} className="text-muted-foreground text-xs">
            Interval (ms)
          </Label>
          <NumField
            id={`${idPrefix}-${layer}-ms`}
            min={0}
            value={value.interval_ms}
            placeholder="Default backoff"
            onChange={(n) => onChange({ ...value, interval_ms: n })}
          />
          <span className="text-muted-foreground text-xs">{human ? `Fixed ${human}` : meta.defInterval}</span>
        </div>
      </div>
      {!compact && <p className="text-muted-foreground text-xs">Blank = default; {meta.offHint}.</p>}
    </div>
  );
}

/** Three per-endpoint retry overrides inside the model profile drawer. */
export function ProfileRetryFields({
  value,
  onChange,
}: {
  value: LLMRetryOverride;
  onChange: (o: LLMRetryOverride) => void;
}) {
  return (
    <div className="grid gap-3 rounded-lg border p-3">
      <div className="grid gap-0.5">
        <Label className="text-sm">Retry Overrides</Label>
        <p className="text-muted-foreground text-xs">
          Applies only to this profile, overriding the global defaults in "Retry & Backoff". Blank = inherit global;
          attempts -1 = disable that layer; setting an interval uses a fixed delay instead of exponential backoff.
          Circuit breaker and intent rerun are process-wide and can only be tuned globally.
        </p>
      </div>
      {(["connect", "empty", "stream"] as const).map((k) => (
        <div key={k} className="border-t pt-3 first:border-t-0 first:pt-0">
          <RetryRuleFields
            compact
            layer={k}
            idPrefix="pf"
            value={value[k]}
            onChange={(r) => onChange({ ...value, [k]: r })}
          />
        </div>
      ))}
    </div>
  );
}

/** "Retry & Backoff" tab: global defaults for all five layers. */
export function RetryPolicyPanel() {
  const [policy, setPolicy] = React.useState<LLMRetryPolicy>(ZERO_POLICY);
  const [loading, setLoading] = React.useState(true);
  const [saving, setSaving] = React.useState(false);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const p = await api.llmRetryPolicy();
      setPolicy({ ...ZERO_POLICY, ...p });
    } catch (e) {
      toast.error(`Failed to load retry policy: ${(e as Error).message}`);
    } finally {
      setLoading(false);
    }
  }, []);

  React.useEffect(() => {
    void load();
  }, [load]);

  async function save() {
    if (saving) return;
    setSaving(true);
    try {
      // Backend clamps out-of-range values and returns the persisted policy; refresh with it for WYSIWYG accuracy.
      const saved = await api.saveLLMRetryPolicy(policy);
      setPolicy({ ...ZERO_POLICY, ...saved });
      toast.success("Saved and applied immediately (in-flight calls keep their previous parameters)");
    } catch (e) {
      toast.error(`Save failed: ${(e as Error).message}`);
    } finally {
      setSaving(false);
    }
  }

  const set = (k: LayerKey) => (r: LLMRetryRule) => setPolicy((p) => ({ ...p, [k]: r }));

  if (loading) {
    return (
      <div className="flex items-center gap-2 rounded-lg border border-dashed p-10 text-muted-foreground text-sm">
        <Loader2Icon className="size-4 animate-spin" /> Loading retry policy…
      </div>
    );
  }

  return (
    <div className="grid gap-4">
      <div className="rounded-lg border bg-muted/30 p-3 text-muted-foreground text-xs leading-relaxed">
        A failed model call passes through five retry layers from inner to outer:
        <span className="text-foreground">
          {" "}
          Connect → Empty Response → Same-Provider Safe Window → Pool Circuit Breaker → Intent Rerun
        </span>
        . Outer layers only run after inner layers are exhausted, so retry counts{" "}
        <span className="text-foreground">multiply</span>—maxing out every layer can burn dozens of requests on a
        single blip. Leaving everything blank preserves the built-in defaults. The first three layers can be overridden
        per model profile.
      </div>

      <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        {(Object.keys(RETRY_LAYERS) as LayerKey[]).map((k) => (
          <RetryRuleFields key={k} layer={k} idPrefix="gl" value={policy[k]} onChange={set(k)} />
        ))}
      </div>

      <div className="flex gap-2">
        <Button onClick={save} disabled={saving}>
          {saving ? <Loader2Icon className="animate-spin" /> : <SaveIcon />}
          Save
        </Button>
        <Button variant="outline" onClick={() => setPolicy(ZERO_POLICY)} disabled={saving}>
          Reset All to Defaults
        </Button>
      </div>
    </div>
  );
}
