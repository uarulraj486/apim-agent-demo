// Command apim-agent creates (or updates), deploys and publishes an API in a
// WSO2 API Manager through its Publisher REST API.
//
// Per-environment settings come from env/<name>.properties (selected with -env
// or APIM_ENV) and can be overridden by environment variables, so the same API
// definition is promoted dev -> test -> qa with only host, backend endpoint and
// endpoint timeout changing.
//
// It detects the product line:
//   - 4.x  (Publisher v4): create/update -> revision -> deploy-revision -> publish
//   - 3.2.x (Publisher v1): create/update with gatewayEnvironments -> publish
//     (3.2.x has no revisions; publishing deploys to the gateway, and updating a
//     published API redeploys it)
package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// envConfig holds the settings from env/<name>.properties. Empty fields fall back to defaults.
type envConfig struct {
	ApimURL               string // apim.url
	GatewayURL            string // gateway.url
	GatewayEnvironment    string // gateway.environment
	GatewayVhost          string // gateway.vhost
	BackendURL            string // backend.url
	EndpointTimeoutMs     int    // endpoint.timeout.ms
	EndpointTimeoutAction string // endpoint.timeout.action
}

// readProperties parses a Java-style .properties file: key=value or key:value
// lines, with # and ! comments.
func readProperties(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	props := map[string]string{}
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == '!' {
			continue
		}
		sep := strings.IndexAny(line, "=:")
		if sep < 0 {
			return nil, fmt.Errorf("%s:%d: expected key=value", path, i+1)
		}
		props[strings.TrimSpace(line[:sep])] = strings.TrimSpace(line[sep+1:])
	}
	return props, nil
}

const maxRevs = 5

var httpClient = &http.Client{Transport: &http.Transport{
	// Local API Manager packs ship a self-signed cert. Set APIM_TLS_VERIFY=true for real certs.
	TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("APIM_TLS_VERIFY") != "true"},
}}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// loadConfig reads env/<name>.properties (if an environment is selected) and
// applies environment-variable overrides on top.
func loadConfig(name, dir string) envConfig {
	var c envConfig
	if name != "" {
		p, err := readProperties(filepath.Join(dir, name+".properties"))
		if err != nil {
			log.Fatalf("environment %q: %v", name, err)
		}
		c = envConfig{
			ApimURL:               p["apim.url"],
			GatewayURL:            p["gateway.url"],
			GatewayEnvironment:    p["gateway.environment"],
			GatewayVhost:          p["gateway.vhost"],
			BackendURL:            p["backend.url"],
			EndpointTimeoutAction: p["endpoint.timeout.action"],
		}
		if v := p["endpoint.timeout.ms"]; v != "" {
			if c.EndpointTimeoutMs, err = strconv.Atoi(v); err != nil {
				log.Fatalf("environment %q: endpoint.timeout.ms: %v", name, err)
			}
		}
	}
	c.ApimURL = strings.TrimRight(env("APIM_URL", c.ApimURL), "/")
	c.GatewayEnvironment = env("APIM_GATEWAY_ENV", c.GatewayEnvironment)
	c.GatewayVhost = env("APIM_GATEWAY_VHOST", c.GatewayVhost)
	c.BackendURL = env("BACKEND_URL", c.BackendURL)
	c.EndpointTimeoutAction = env("ENDPOINT_TIMEOUT_ACTION", c.EndpointTimeoutAction)
	if v := os.Getenv("ENDPOINT_TIMEOUT_MS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			log.Fatalf("ENDPOINT_TIMEOUT_MS: %v", err)
		}
		c.EndpointTimeoutMs = n
	}
	if c.ApimURL == "" {
		c.ApimURL = "https://localhost:9443"
	}
	if c.GatewayVhost == "" {
		c.GatewayVhost = "localhost"
	}
	if c.EndpointTimeoutAction == "" {
		c.EndpointTimeoutAction = "fault"
	}
	return c
}

// applyEndpoint overwrites the production and sandbox endpoint URL and timeout
// in the API definition with the environment's values.
func applyEndpoint(spec map[string]any, c envConfig) {
	ec, _ := spec["endpointConfig"].(map[string]any)
	if ec == nil {
		ec = map[string]any{"endpoint_type": "http"}
		spec["endpointConfig"] = ec
	}
	for _, k := range []string{"production_endpoints", "sandbox_endpoints"} {
		ep, _ := ec[k].(map[string]any)
		if ep == nil {
			ep = map[string]any{}
			ec[k] = ep
		}
		if c.BackendURL != "" {
			ep["url"] = c.BackendURL
		}
		if c.EndpointTimeoutMs > 0 {
			cfg, _ := ep["config"].(map[string]any)
			if cfg == nil {
				cfg = map[string]any{}
				ep["config"] = cfg
			}
			// Rendered by API Manager as <timeout><duration/><responseAction/></timeout>.
			cfg["actionDuration"] = strconv.Itoa(c.EndpointTimeoutMs)
			cfg["actionSelect"] = c.EndpointTimeoutAction
		}
	}
}

type authFn func(*http.Request)

// call performs a request and decodes a JSON object response. Non-2xx is an error.
func call(method, u string, body []byte, ctype string, auth authFn) (map[string]any, int, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, u, rdr)
	if err != nil {
		return nil, 0, err
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	auth(req)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("%s %s -> %d: %s", method, u, resp.StatusCode, b)
	}
	out := map[string]any{}
	if len(b) > 0 && b[0] == '{' {
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, resp.StatusCode, err
		}
	} else if len(b) > 0 && b[0] == '[' {
		var arr []any
		json.Unmarshal(b, &arr)
		out["list"] = arr
	}
	return out, resp.StatusCode, nil
}

func must(m map[string]any, _ int, err error) map[string]any {
	if err != nil {
		log.Fatal(err)
	}
	return m
}

func main() {
	log.SetFlags(0)
	envName := flag.String("env", os.Getenv("APIM_ENV"), "environment name; loads <env-dir>/<env>.properties")
	envDir := flag.String("env-dir", "env", "directory holding per-environment config files")
	apiFile := flag.String("api", env("API_FILE", "api/hello-api.json"), "API definition file")
	flag.Parse()

	cfg := loadConfig(*envName, *envDir)
	user, pass := env("APIM_USER", "admin"), env("APIM_PASS", "admin")
	base := cfg.ApimURL
	log.Printf("[0] env=%q apim=%s backend=%s timeout=%dms(%s)",
		*envName, base, cfg.BackendURL, cfg.EndpointTimeoutMs, cfg.EndpointTimeoutAction)

	basic := func(r *http.Request) { r.SetBasicAuth(user, pass) }

	// 1. Dynamic client registration
	dcr := must(call("POST", base+"/client-registration/v0.17/register",
		[]byte(fmt.Sprintf(`{"clientName":"gh_apim_agent","owner":%q,"grantType":"password refresh_token","saasApp":true}`, user)),
		"application/json", basic))
	cid, csec := dcr["clientId"].(string), dcr["clientSecret"].(string)
	log.Println("[1] registered client", cid)

	// 2. Access token with Publisher scopes
	form := url.Values{
		"grant_type": {"password"}, "username": {user}, "password": {pass},
		"scope": {"apim:api_view apim:api_create apim:api_publish apim:api_manage"},
	}
	tok := must(call("POST", base+"/oauth2/token", []byte(form.Encode()),
		"application/x-www-form-urlencoded", func(r *http.Request) { r.SetBasicAuth(cid, csec) }))
	bearer := func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok["access_token"].(string)) }
	log.Println("[2] token scopes:", tok["scope"])

	// 3. Detect Publisher API version
	pub, v4 := base+"/api/am/publisher/v4", true
	if _, code, _ := call("GET", pub+"/apis?limit=1", nil, "", bearer); code == 404 {
		pub, v4 = base+"/api/am/publisher/v1", false
	}
	log.Println("[3] publisher endpoint:", pub)

	// 4. Load the API definition and apply the environment's endpoint settings
	raw, err := os.ReadFile(*apiFile)
	if err != nil {
		log.Fatal(err)
	}
	var spec map[string]any
	if err := json.Unmarshal(raw, &spec); err != nil {
		log.Fatal(err)
	}
	applyEndpoint(spec, cfg)
	if !v4 {
		gw := cfg.GatewayEnvironment
		if gw == "" {
			gw = "Production and Sandbox"
		}
		spec["gatewayEnvironments"] = []string{gw}
	}

	// 5. Create or update
	q := url.QueryEscape(fmt.Sprintf("name:%s version:%s", spec["name"], spec["version"]))
	found := must(call("GET", pub+"/apis?query="+q, nil, "", bearer))
	var apiID string
	for _, it := range asList(found["list"]) {
		a := it.(map[string]any)
		if a["name"] == spec["name"] && a["version"] == spec["version"] {
			apiID = a["id"].(string)
		}
	}
	if apiID == "" {
		body, _ := json.Marshal(spec)
		apiID = must(call("POST", pub+"/apis", body, "application/json", bearer))["id"].(string)
		log.Println("[5] created API", apiID)
	} else {
		// Merge our fields over the current definition so server-managed fields are kept.
		cur := must(call("GET", pub+"/apis/"+apiID, nil, "", bearer))
		for k, v := range spec {
			cur[k] = v
		}
		body, _ := json.Marshal(cur)
		must(call("PUT", pub+"/apis/"+apiID, body, "application/json", bearer))
		log.Println("[5] updated API", apiID)
	}

	// 6. Deploy (4.x only; 3.2.x deploys on publish / update of a published API)
	if v4 {
		deployV4(pub, apiID, cfg, bearer)
	}

	// 7. Publish (no-op if already published)
	cur := must(call("GET", pub+"/apis/"+apiID, nil, "", bearer))
	if cur["lifeCycleStatus"] != "PUBLISHED" {
		must(call("POST", pub+"/apis/change-lifecycle?action=Publish&apiId="+apiID, nil, "", bearer))
		log.Println("[7] published")
	} else {
		log.Println("[7] already PUBLISHED")
	}
	log.Printf("done: %s %s -> context %s", spec["name"], spec["version"], spec["context"])
}

func deployV4(pub, apiID string, cfg envConfig, bearer authFn) {
	revs := asList(must(call("GET", pub+"/apis/"+apiID+"/revisions", nil, "", bearer))["list"])
	if len(revs) >= maxRevs {
		// Delete the oldest undeployed revision to stay under the revision limit.
		for _, it := range revs {
			r := it.(map[string]any)
			if len(asList(r["deploymentInfo"])) == 0 {
				must(call("DELETE", pub+"/apis/"+apiID+"/revisions/"+r["id"].(string), nil, "", bearer))
				break
			}
		}
	}
	desc, _ := json.Marshal(map[string]string{"description": "CI " + os.Getenv("GITHUB_SHA")})
	rev := must(call("POST", pub+"/apis/"+apiID+"/revisions", desc, "application/json", bearer))["id"].(string)
	gw := cfg.GatewayEnvironment
	if gw == "" {
		gw = "Default"
	}
	dep, _ := json.Marshal([]map[string]any{{"name": gw, "vhost": cfg.GatewayVhost, "displayOnDevportal": true}})
	must(call("POST", pub+"/apis/"+apiID+"/deploy-revision?revisionId="+rev, dep, "application/json", bearer))
	log.Println("[6] deployed revision", rev, "to", gw)
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}
