package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpoints(t *testing.T) {
	mux := newMux()
	cases := []struct {
		method, path, body string
		code               int
		want               string
	}{
		{"GET", "/greet?name=Dev", "", 200, `"message":"Hello, Dev"`},
		{"GET", "/health", "", 200, `"status":"UP"`},
		{"POST", "/echo", `{"id":7}`, 200, `"received":{"id":7}`},
		{"GET", "/status?code=503", "", 503, `"status":503`},
		{"GET", "/status?code=abc", "", 400, `code must be 200-599`},
		{"DELETE", "/greet", "", 405, ""},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("%s %s: got %d %s", c.method, c.path, rec.Code, rec.Body.String())
		}
		if c.code < 405 && !strings.Contains(rec.Body.String(), `"backend":"dev"`) {
			t.Errorf("%s %s: missing backend tag: %s", c.method, c.path, rec.Body.String())
		}
	}
}
