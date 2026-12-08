// Command apim-agent creates (or updates), deploys and publishes an API in a
// local WSO2 API Manager through its Publisher REST API.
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
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

var (
	base       = env("APIM_URL", "https://localhost:9443")
	user       = env("APIM_USER", "admin")
	pass       = env("APIM_PASS", "admin")
	apiFile    = env("API_FILE", "api/hello-api.json")
	gwEnv      = env("APIM_GATEWAY_ENV", "")
	gwVhost    = env("APIM_GATEWAY_VHOST", "localhost")
	maxRevs    = 5
	httpClient = &http.Client{Transport: &http.Transport{
		// Local API Manager packs ship a self-signed cert. Use a truststore beyond local dev.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("APIM_TLS_VERIFY") != "true"},
	}}
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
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

	// 4. Load the API definition
	raw, err := os.ReadFile(apiFile)
	if err != nil {
		log.Fatal(err)
	}
	var spec map[string]any
	if err := json.Unmarshal(raw, &spec); err != nil {
		log.Fatal(err)
	}
	if !v4 {
		env := gwEnv
		if env == "" {
			env = "Production and Sandbox"
		}
		spec["gatewayEnvironments"] = []string{env}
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
		deployV4(pub, apiID, bearer)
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

func deployV4(pub, apiID string, bearer authFn) {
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
	env := gwEnv
	if env == "" {
		env = "Default"
	}
	dep, _ := json.Marshal([]map[string]any{{"name": env, "vhost": gwVhost, "displayOnDevportal": true}})
	must(call("POST", pub+"/apis/"+apiID+"/deploy-revision?revisionId="+rev, dep, "application/json", bearer))
	log.Println("[6] deployed revision", rev, "to", env)
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}

func init() {
	base = strings.TrimRight(base, "/")
}
