package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGreet(t *testing.T) {
	rec := httptest.NewRecorder()
	greet(rec, httptest.NewRequest("GET", "/greet?name=Dev", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Hello, Dev") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}
