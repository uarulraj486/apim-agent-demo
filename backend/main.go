// Command hello-backend is the sample service fronted by the HelloAPI in API Manager.
//
// Endpoints (all JSON, all tagged with the backend's environment name):
//
//	GET  /greet?name=&delayMs=   greeting; delayMs simulates a slow backend
//	GET  /health                 liveness check
//	POST /echo                   echoes the request body and selected headers
//	GET  /status?code=           returns the given HTTP status code
//
// PORT sets the listen port (default 8080); BACKEND_ENV names the environment (default dev).
package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

var backendEnv = "dev"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if v := os.Getenv("BACKEND_ENV"); v != "" {
		backendEnv = v
	}
	log.Printf("hello-backend (%s) listening on :%s", backendEnv, port)
	log.Fatal(http.ListenAndServe(":"+port, newMux()))
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /greet", greet)
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("POST /echo", echo)
	mux.HandleFunc("GET /status", status)
	return mux
}

func reply(w http.ResponseWriter, code int, body map[string]any) {
	body["backend"] = backendEnv
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(body)
}

func greet(w http.ResponseWriter, r *http.Request) {
	// delayMs simulates a slow backend, for testing the gateway endpoint timeout.
	if d, err := strconv.Atoi(r.URL.Query().Get("delayMs")); err == nil && d > 0 {
		time.Sleep(time.Duration(d) * time.Millisecond)
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}
	reply(w, http.StatusOK, map[string]any{"message": "Hello, " + name})
}

func health(w http.ResponseWriter, r *http.Request) {
	reply(w, http.StatusOK, map[string]any{"status": "UP"})
}

func echo(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		reply(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	var payload any
	if json.Unmarshal(b, &payload) != nil {
		payload = string(b)
	}
	reply(w, http.StatusOK, map[string]any{
		"received":    payload,
		"contentType": r.Header.Get("Content-Type"),
		"hasAuthHdr":  r.Header.Get("Authorization") != "",
	})
}

func status(w http.ResponseWriter, r *http.Request) {
	code, err := strconv.Atoi(r.URL.Query().Get("code"))
	if err != nil || code < 200 || code > 599 {
		reply(w, http.StatusBadRequest, map[string]any{"error": "code must be 200-599"})
		return
	}
	reply(w, code, map[string]any{"status": code})
}
