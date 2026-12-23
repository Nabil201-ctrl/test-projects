package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// buildTime is injected at build time via -ldflags '-X main.buildTime=...'.
var buildTime = ""

var version = "1.0.1"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
  "message": "Go Test App",
  "runtime": "Go",
  "version": "%s",
  "path": "%s",
  "method": "%s",
  "buildTime": "%s",
  "deployId": "%s"
}`, version, r.URL.Path, r.Method, buildTime, os.Getenv("DEPLOY_ID"))
	})

	http.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"name":      "deplogram-test-go",
			"version":   version,
			"runtime":   "Go",
			"buildTime": buildTime,
			"deployId":  os.Getenv("DEPLOY_ID"),
		})
	})

	addr := ":" + port
	log.Printf("Server running on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
