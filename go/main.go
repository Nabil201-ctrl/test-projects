package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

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
  "version": "1.21+",
  "path": "%s",
  "method": "%s",
  "timestamp": "%s"
}`, r.URL.Path, r.Method, "now")
	})

	addr := ":" + port
	log.Printf("Server running on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
