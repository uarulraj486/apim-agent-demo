// Command apim-agent creates (or updates), deploys and publishes an API in a
// WSO2 API Manager through its Publisher REST API.
//
// The API definition is a template: values that differ per environment are
// written as ${key} placeholders (for example ${production.endpoint.url} and
// ${sandbox.endpoint.url}) and replaced with the values from
// env/<name>.properties (selected with -env or APIM_ENV). An environment
// variable named after the key (production.endpoint.url ->
// PRODUCTION_ENDPOINT_URL) overrides the file. Deployment fails if any
// placeholder has no value, so the same template is promoted dev -> test -> qa
// with nothing hard-coded.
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
	"regexp"
	"sort"
	"strings"
)

const maxRevs = 5

var httpClient = &http.Client{Transport: &http.Transport{
	// Local API Manager packs ship a self-signed cert. Set APIM_TLS_VERIFY=true for real certs.
	TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("APIM_TLS_VERIFY") != "true"},
}}

// defaults apply when neither the properties file nor the environment sets a key.
var defaults = map[string]string{
	"apim.url":      "https://localhost:9443",
	"gateway.vhost": "localhost",
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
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

// envKey maps a property key to its overriding environment variable:
// production.endpoint.url -> PRODUCTION_ENDPOINT_URL.
func envKey(key string) string {
	return strings.ToUpper(strings.NewReplacer(".", "_", "-", "_").Replace(key))
}

// config resolves property values: environment variable, then properties file, then default.
type config map[string]string

func loadConfig(name, dir string) config {
	c := config{}
	if name != "" {
		p, err := readProperties(filepath.Join(dir, name+".properties"))
		if err != nil {
			log.Fatalf("environment %q: %v", name, err)
		}
		c = p
	}
	return c
}

func (c config) get(key string) string {
	if v := os.Getenv(envKey(key)); v != "" {
		return v
	}
	if v := c[key]; v != "" {
		return v
	}
	return defaults[key]
}

var placeholder = regexp.MustCompile(`\$\{([A-Za-z0-9_.-]+)\}`)

// render replaces every ${key} in the template with its resolved value
// (JSON-escaped, since placeholders sit inside JSON strings). It returns the
// keys it used and fails listing every placeholder that has no value.
func render(tmpl []byte, c config) ([]byte, map[string]string, error) {
	used := map[string]string{}
	var missing []string
	out := placeholder.ReplaceAllFunc(tmpl, func(m []byte) []byte {
		key := string(placeholder.FindSubmatch(m)[1])
		v := c.get(key)
		if v == "" {
			missing = append(missing, key)
			return m
		}
		used[key] = v
		esc, _ := json.Marshal(v)
		return esc[1 : len(esc)-1]
	})
	if len(missing) > 0 {
		return nil, nil, fmt.Errorf("no value for placeholder(s) %s: set them in the properties file or as %s",
			strings.Join(missing, ", "), envKey(missing[0]))
	}
	return out, used, nil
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
	envDir := flag.String("env-dir", "env", "directory holding per-environment properties files")
	apiFile := flag.String("api", env("API_FILE", "api/hello-api.json"), "API definition template")
	flag.Parse()

	cfg := loadConfig(*envName, *envDir)
	user, pass := env("APIM_USER", "admin"), env("APIM_PASS", "admin")
	base := strings.TrimRight(cfg.get("apim.url"), "/")

	// 0. Render the API definition template for this environment
	tmpl, err := os.ReadFile(*apiFile)
	if err != nil {
		log.Fatal(err)
	}
	rendered, used, err := render(tmpl, cfg)
	if err != nil {
		log.Fatalf("%s: %v", *apiFile, err)
	}
	var spec map[string]any
	if err := json.Unmarshal(rendered, &spec); err != nil {
		log.Fatalf("%s after substitution: %v", *apiFile, err)
	}
	log.Printf("[0] env=%q apim=%s", *envName, base)
	keys := make([]string, 0, len(used))
	for k := range used {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		log.Printf("    ${%s} -> %s", k, used[k])
	}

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

	// 4. 3.2.x publishes to gateway environments named on the API itself
	if !v4 {
		gw := cfg.get("gateway.environment")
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

func deployV4(pub, apiID string, cfg config, bearer authFn) {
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
	gw := cfg.get("gateway.environment")
	if gw == "" {
		gw = "Default"
	}
	dep, _ := json.Marshal([]map[string]any{{"name": gw, "vhost": cfg.get("gateway.vhost"), "displayOnDevportal": true}})
	must(call("POST", pub+"/apis/"+apiID+"/deploy-revision?revisionId="+rev, dep, "application/json", bearer))
	log.Println("[6] deployed revision", rev, "to", gw)
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}
