package playwright

import (
	"testing"

	"github.com/rocketship-ai/rocketship/internal/dsl"
)

func TestParseScriptConfigAllowsExternalWebSocket(t *testing.T) {
	config := map[string]interface{}{
		"role":        "script",
		"ws_endpoint": "{{ .env.BROWSER_WSS_ENDPOINT }}",
		"script":      "page.goto('https://example.com')",
	}
	ctx := dsl.TemplateContext{
		Env: map[string]string{
			"BROWSER_WSS_ENDPOINT": "wss://browser.example.test/connect/example?token=secret",
		},
	}

	got, err := parseScriptConfig(config, ctx)
	if err != nil {
		t.Fatalf("parseScriptConfig() error = %v", err)
	}
	if got.SessionID != "" {
		t.Fatalf("SessionID = %q, want empty", got.SessionID)
	}
	if got.WSEndpoint != ctx.Env["BROWSER_WSS_ENDPOINT"] {
		t.Fatalf("WSEndpoint = %q, want %q", got.WSEndpoint, ctx.Env["BROWSER_WSS_ENDPOINT"])
	}
}

func TestParseScriptConfigRequiresSessionOrEndpoint(t *testing.T) {
	config := map[string]interface{}{
		"role":   "script",
		"script": "page.goto('https://example.com')",
	}

	_, err := parseScriptConfig(config, dsl.TemplateContext{})
	if err == nil {
		t.Fatal("parseScriptConfig() error = nil, want an error")
	}
}

func TestParseScriptConfigRejectsAmbiguousBrowserSource(t *testing.T) {
	config := map[string]interface{}{
		"role":        "script",
		"session_id":  "local-session",
		"ws_endpoint": "wss://browser.example.test/connect/example",
		"script":      "page.goto('https://example.com')",
	}

	_, err := parseScriptConfig(config, dsl.TemplateContext{})
	if err == nil {
		t.Fatal("parseScriptConfig() error = nil, want an error")
	}
}

func TestRedactWSEndpoint(t *testing.T) {
	got := redactWSEndpoint("wss://user:password@browser.example.test:443/connect/example?token=secret#fragment")
	want := "wss://browser.example.test:443/connect/example?<redacted>"
	if got != want {
		t.Fatalf("redactWSEndpoint() = %q, want %q", got, want)
	}
}
