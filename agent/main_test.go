package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeProps(t *testing.T) string {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test.properties"), []byte(`
# test env
apim.url = https://apim-test:9443
production.endpoint.url=http://backend-test:8080
! alt comment
production.endpoint.timeout.ms=60000
production.endpoint.timeout.action=fault
gateway.environment=Production and Sandbox
`), 0o644)
	return dir
}

const tmpl = `{"endpointConfig":{"production_endpoints":{"url":"${production.endpoint.url}",
 "config":{"actionDuration":"${production.endpoint.timeout.ms}","actionSelect":"${production.endpoint.timeout.action}"}}}}`

func TestRenderFromProperties(t *testing.T) {
	c := loadConfig("test", writeProps(t))
	out, used, err := render([]byte(tmpl), c)
	if err != nil {
		t.Fatal(err)
	}
	var spec map[string]any
	if err := json.Unmarshal(out, &spec); err != nil {
		t.Fatalf("rendered JSON invalid: %v\n%s", err, out)
	}
	ep := spec["endpointConfig"].(map[string]any)["production_endpoints"].(map[string]any)
	cfg := ep["config"].(map[string]any)
	if ep["url"] != "http://backend-test:8080" || cfg["actionDuration"] != "60000" || cfg["actionSelect"] != "fault" {
		t.Fatalf("placeholders not replaced: %s", out)
	}
	if len(used) != 3 || c.get("gateway.environment") != "Production and Sandbox" || c.get("apim.url") != "https://apim-test:9443" {
		t.Fatalf("unexpected config: used=%v", used)
	}
}

func TestEnvVarOverridesProperty(t *testing.T) {
	t.Setenv("PRODUCTION_ENDPOINT_URL", "http://override:9000")
	t.Setenv("PRODUCTION_ENDPOINT_TIMEOUT_MS", "15000")
	out, _, err := render([]byte(tmpl), loadConfig("test", writeProps(t)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"http://override:9000"`) || !strings.Contains(string(out), `"15000"`) {
		t.Fatalf("env override not applied: %s", out)
	}
}

func TestMissingPlaceholderFails(t *testing.T) {
	_, _, err := render([]byte(`{"url":"${production.endpoint.url}","x":"${not.defined}"}`), loadConfig("test", writeProps(t)))
	if err == nil || !strings.Contains(err.Error(), "not.defined") || strings.Contains(err.Error(), "production.endpoint.url,") {
		t.Fatalf("want error naming only not.defined, got %v", err)
	}
}

func TestValueIsJSONEscaped(t *testing.T) {
	t.Setenv("PRODUCTION_ENDPOINT_URL", `http://x/"q"`)
	out, _, err := render([]byte(`{"url":"${production.endpoint.url}"}`), config{})
	if err != nil || !json.Valid(out) {
		t.Fatalf("escaped output invalid: %v %s", err, out)
	}
}
