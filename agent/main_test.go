package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigFileThenEnvOverride(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test.properties"), []byte(`
# test env
apim.url = https://apim-test:9443/
backend.url=http://backend-test:8080
! alt comment
endpoint.timeout.ms=60000
gateway.environment=Production and Sandbox
`), 0o644)

	c := loadConfig("test", dir)
	if c.ApimURL != "https://apim-test:9443" || c.BackendURL != "http://backend-test:8080" ||
		c.EndpointTimeoutMs != 60000 || c.EndpointTimeoutAction != "fault" ||
		c.GatewayEnvironment != "Production and Sandbox" {
		t.Fatalf("file config not applied: %+v", c)
	}

	t.Setenv("BACKEND_URL", "http://override:9000")
	t.Setenv("ENDPOINT_TIMEOUT_MS", "15000")
	c = loadConfig("test", dir)
	if c.BackendURL != "http://override:9000" || c.EndpointTimeoutMs != 15000 {
		t.Fatalf("env override not applied: %+v", c)
	}
}

func TestApplyEndpoint(t *testing.T) {
	spec := map[string]any{"endpointConfig": map[string]any{
		"endpoint_type":        "http",
		"production_endpoints": map[string]any{"url": "http://old"},
	}}
	applyEndpoint(spec, envConfig{BackendURL: "http://new", EndpointTimeoutMs: 45000, EndpointTimeoutAction: "fault"})

	ec := spec["endpointConfig"].(map[string]any)
	for _, k := range []string{"production_endpoints", "sandbox_endpoints"} {
		ep := ec[k].(map[string]any)
		cfg := ep["config"].(map[string]any)
		if ep["url"] != "http://new" || cfg["actionDuration"] != "45000" || cfg["actionSelect"] != "fault" {
			t.Fatalf("%s not updated: %v", k, ep)
		}
	}
}
