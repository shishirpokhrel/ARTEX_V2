// Channel field definitions and config value parsing utilities.
//
// Separated from the page because this file is **data**, not view: it describes
// what fields each channel has, which control type each uses, and bidirectional
// conversion between form text and config values (JSON). Keeping it separate means
// adding a channel only touches this file without modifying the page itself.
// Display names and descriptions for channel types. Kept in the frontend since they
// only affect UI copy and the backend does not need to know them.
export const KIND_LABEL: Record<string, string> = {
  dingtalk: "DingTalk",
  feishu: "Feishu",
  wecom: "WeCom",
  webhook: "Webhook",
  telegram: "Telegram",
  email: "Email",
};

// Configuration field definitions for each channel.
//
// We intentionally keep a frontend field table instead of having the backend serve a schema:
// the backend only handles validation (required/format), while the UI needs layout and
// control types—two different concerns. The only coupling point is secret_keys, where the
// backend indicates which fields should render as password inputs, because only each channel
// implementation knows which values are secrets (e.g., for WeCom the whole webhook is a secret,
// whereas for DingTalk only the signing secret is). Missing an entry when adding a channel
// simply renders an empty form with a prompt rather than failing silently.
export type FieldKind = "text" | "password" | "number" | "select" | "textarea" | "switch" | "kv" | "list";
export interface FieldDef {
  key: string;
  label: string;
  kind: FieldKind;
  placeholder?: string;
  help?: string;
  options?: { value: string; label: string }[];
}
export const CHANNEL_FIELDS: Record<string, FieldDef[]> = {
  dingtalk: [
    {
      key: "webhook",
      label: "Webhook URL",
      kind: "text",
      placeholder: "https://oapi.dingtalk.com/robot/send?access_token=...",
    },
    {
      key: "secret",
      label: "Signing Secret",
      kind: "password",
      help: 'Required when the bot security setting is "Sign"; leave blank for "Custom Keywords" or none',
    },
  ],
  feishu: [
    {
      key: "webhook",
      label: "Webhook URL",
      kind: "text",
      placeholder: "https://open.feishu.cn/open-apis/bot/v2/hook/...",
    },
    { key: "secret", label: "Signature Verification Secret", kind: "password", help: 'Required when "Signature Verification" is enabled on the bot; otherwise leave blank' },
  ],
  wecom: [
    {
      key: "webhook",
      label: "Webhook URL",
      kind: "text",
      placeholder: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=...",
    },
  ],
  webhook: [
    { key: "url", label: "Target URL", kind: "text", placeholder: "https://your-endpoint.example.com/hook" },
    {
      key: "method",
      label: "HTTP Method",
      kind: "select",
      options: [
        { value: "POST", label: "POST (with body)" },
        { value: "PUT", label: "PUT (with body)" },
        { value: "PATCH", label: "PATCH (with body)" },
        { value: "GET", label: "GET (without body)" },
      ],
    },
    { key: "headers", label: "Custom Headers", kind: "kv", help: "One KEY=VALUE per line, e.g. Authorization=Bearer xxx" },
    {
      key: "body_template",
      label: "Body Template",
      kind: "textarea",
      help:
        "Leave blank to use the built-in default template. Variables: {{.Title}} {{.Batch}} {{.Count}} {{.HomeURL}} {{.SentAt}}, " +
        "plus .Name/.VulnClass/.Severity/.Summary/.Assets/.DetailURL/.StatusLabel inside range .Items. " +
        "Use {{json .Xxx}} instead of {{.Xxx}} when interpolating strings so quotes in titles don't break JSON.",
    },
  ],
  telegram: [
    { key: "bot_token", label: "Bot Token", kind: "password", placeholder: "123456:ABC-DEF..." },
    { key: "chat_id", label: "Chat ID", kind: "text", placeholder: "-1001234567890" },
    {
      key: "base_url",
      label: "API Base URL",
      kind: "text",
      placeholder: "https://api.telegram.org",
      help: "Leave blank for the official API; set if using a self-hosted Bot API reverse proxy",
    },
  ],
  email: [
    { key: "host", label: "SMTP Host", kind: "text", placeholder: "smtp.example.com" },
    {
      key: "port",
      label: "Port",
      kind: "number",
      placeholder: "587",
      help: '587 uses STARTTLS; for 465, enable "Implicit TLS"',
    },
    { key: "username", label: "Username", kind: "text" },
    { key: "password", label: "Password / App Password", kind: "password" },
    { key: "from", label: "Sender", kind: "text", placeholder: "artex@example.com" },
    { key: "to", label: "Recipients", kind: "list", help: "Separate multiple addresses with commas" },
    { key: "tls", label: "Implicit TLS", kind: "switch", help: "Enable for port 465; keep off for 587 (STARTTLS is automatic)" },
  ],
};

export const SEVERITY_OPTIONS = [
  { value: "", label: "Any" },
  { value: "low", label: "Low & above" },
  { value: "medium", label: "Medium & above" },
  { value: "high", label: "High & above" },
  { value: "critical", label: "Critical only" },
];

export type ChannelForm = {
  name: string;
  kind: string;
  mode: "realtime" | "digest";
  enabled: boolean;
  ratePerMin: string;
  config: Record<string, unknown>;
  minSeverity: string;
  includeText: string;
  excludeText: string;
  taskIDsText: string;
  assetIDsText: string;
  onStatusChange: boolean;
};

export const emptyForm = (kind: string): ChannelForm => ({
  name: "",
  kind,
  mode: "realtime",
  enabled: true,
  ratePerMin: "",
  config: {},
  minSeverity: "",
  includeText: "",
  excludeText: "",
  taskIDsText: "",
  assetIDsText: "",
  onStatusChange: false,
});

// parseKV parses a "KEY=VALUE per line" textarea.
export function parseKV(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const line of text.split("\n")) {
    const t = line.trim();
    if (!t) continue;
    const i = t.indexOf("=");
    if (i > 0) out[t.slice(0, i).trim()] = t.slice(i + 1).trim();
  }
  return out;
}
// parseIDs parses a comma- or whitespace-separated list of IDs.
export function parseIDs(text: string): number[] {
  return text
    .split(/[\s,，]+/)
    .map((s) => s.trim())
    .filter(Boolean)
    .map((s) => Number(s))
    .filter((n) => Number.isFinite(n) && n > 0);
}
// parseKeywords parses a newline- or comma-separated list of keywords (vulnerability type names may contain spaces, so split by newline or comma).
export function parseKeywords(text: string): string[] {
  return text
    .split(/[\n,，]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}
