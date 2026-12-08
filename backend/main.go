// Command hello-backend is the sample service fronted by the HelloAPI in API Manager.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/greet", greet)
	log.Println("hello-backend listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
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
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Hello, " + name})
}
