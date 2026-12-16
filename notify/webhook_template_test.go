package notify

import (
	"context"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// This file locks down the **capability boundary** of generic Webhook templates.
//
// This is the only place in the entire package where user-supplied strings are evaluated as code,
// so we explicitly define what it can and cannot do and enforce those properties with tests--
// otherwise someone casually adding a method to the template context or a readFile helper to FuncMap
// would silently expand the attack surface in an innocent-looking diff.

// TestTemplateContextHasNoMethods is the most important invariant.
//
// text/template can invoke exported methods ({{.Foo}} accesses either fields or methods). Thus,
// exposing any type with exported methods in the template context exposes those methods to template
// authors. This context deliberately consists of pure data only (exported fields, zero methods).
//
// If this fails: someone added a method to webhookTemplateData / webhookItem. Before allowing it,
// verify that template authors cannot abuse that method to read unintended internal state.
func TestTemplateContextHasNoMethods(t *testing.T) {
	for _, v := range []any{webhookTemplateData{}, webhookItem{}} {
		typ := reflect.TypeOf(v)
		if n := typ.NumMethod(); n != 0 {
			var names []string
			for i := 0; i < n; i++ {
				names = append(names, typ.Method(i).Name)
			}
			t.Fatalf("%s exposes %d method(s) (%s): text/template can invoke them, "+
				"granting those capabilities to template authors", typ.Name(), n, strings.Join(names, ", "))
		}
	}
}

// TestTemplateFuncsAreMinimal locks down the function set exposed to templates.
//
// Every function in FuncMap adds a capability. Currently only json and jsons exist, solely to
// serialize values into JSON fragments--no file I/O, no network requests, no command execution.
func TestTemplateFuncsAreMinimal(t *testing.T) {
	var got []string
	for name := range webhookTemplateFuncs {
		got = append(got, name)
	}
	sort.Strings(got)
	want := []string{"json", "jsons"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("template function set changed: got %v, want %v; before adding a function, "+
			"verify it does not expand capabilities (no file I/O, network requests, or command execution)", got, want)
	}
}

// TestTemplateCannotReachUnknownData covers out-of-bounds field access in templates:
// accessing nonexistent fields must fail rather than echoing something, and errors must not leak internal data.
func TestTemplateCannotReachUnknownData(t *testing.T) {
	msg := singleMsg()
	_, err := renderWebhookBody(`{"x": {{.Environment}}, "y": {{.Env}}}`, msg)
	if err == nil {
		t.Fatal("accessing nonexistent fields should fail")
	}
	// Error must not contain real message content from the template context (finding title/summary).
	for _, leak := range []string{msg.Items[0].Name, msg.Items[0].VulnClass, msg.Items[0].Summary} {
		if leak != "" && strings.Contains(err.Error(), leak) {
			t.Errorf("template error leaked message content %q: %v", leak, err)
		}
	}
}

// TestTemplateRenderFailsPermanently ensures malformed templates are treated as configuration errors
// that will not self-heal on retry. Marking them retryable would waste three backoff cycles per delivery.
func TestTemplateRenderFailsPermanently(t *testing.T) {
	cfg := map[string]any{
		"url":           "https://example.com/hook",
		"body_template": `{{.Items.`,
	}
	if err := (webhookChannel{}).Validate(cfg); err == nil {
		t.Fatal("template syntax errors should be rejected during validation")
	}
	// Even if validation is bypassed, Send must classify it as a permanent failure instead of retrying.
	_, err := (webhookChannel{}).Send(context.Background(), cfg, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("broken template should be a permanent failure, got %v", err)
	}
}

// TestTemplateCanOnlyProduceJSON enforces that template output must be valid JSON,
// which also blocks using templates to emit plain text for smuggling other protocols.
func TestTemplateCanOnlyProduceJSON(t *testing.T) {
	// Valid template passes.
	ok := map[string]any{"url": "https://example.com/hook", "body_template": `{"t":{{json .Title}}}`}
	if err := (webhookChannel{}).Validate(ok); err != nil {
		t.Fatalf("valid template should pass validation: %v", err)
	}
	// Non-JSON output must be rejected rather than sent as-is.
	bad := map[string]any{"url": "http://127.0.0.1:1/hook", "body_template": `not json {{.Count}}`}
	_, err := (webhookChannel{}).Send(context.Background(), bad, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("non-JSON output should be a permanent failure, got %v", err)
	}
	if !strings.Contains(err.Error(), "valid JSON") {
		t.Errorf("error message should indicate a JSON issue, got %v", err)
	}
}
