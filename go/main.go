package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// buildTime is injected at build time via -ldflags '-X main.buildTime=...'.
var buildTime = ""

const (
	appName     = "deplogram-test-go"
	version     = "1.0.1"
	runtime     = "Go"
	portEnv     = "PORT"
	buildTimeEnv = "BUILD_TIMESTAMP"
	defaultPort = "8080"
)

func effectiveBuildTime() string {
	if buildTime != "" {
		return buildTime
	}
	return os.Getenv(buildTimeEnv)
}

type envInfo struct {
	Port        string `json:"port"`
	GoEnv       string `json:"env,omitempty"`
	BuildTimeSet bool  `json:"buildTimeSet"`
	DeployIdSet  bool  `json:"deployIdSet"`
	BuildTime    string `json:"buildTime,omitempty"`
	DeployId     string `json:"deployId,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func now() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
}

func clientIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.Header.Get("X-Real-IP")
	}
	if ip == "" {
		ip = r.RemoteAddr
		if colon := strings.LastIndex(ip, ":"); colon >= 0 {
			ip = ip[:colon]
		}
	}
	if parts := strings.Split(ip, ","); len(parts) > 0 {
		ip = strings.TrimSpace(parts[0])
	}
	return ip
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"message":   fmt.Sprintf("%s Test App", runtime),
		"runtime":   runtime,
		"version":   version,
		"path":      r.URL.Path,
		"method":    r.Method,
		"timestamp": now(),
		"buildTime": effectiveBuildTime(),
		"deployId":  os.Getenv("DEPLOY_ID"),
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"runtime":   runtime,
		"version":   version,
		"timestamp": now(),
	})
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":      appName,
		"version":   version,
		"runtime":   runtime,
		"buildTime": effectiveBuildTime(),
		"deployId":  os.Getenv("DEPLOY_ID"),
	})
}

func echoHandler(w http.ResponseWriter, r *http.Request) {
	body := map[string]any{}
	_ = json.NewDecoder(r.Body).Decode(&body)
	writeJSON(w, http.StatusOK, map[string]any{
		"method":  r.Method,
		"path":    r.URL.Path,
		"query":   r.URL.Query(),
		"headers": r.Header,
		"body":    body,
		"ip":      clientIP(r),
	})
}

func configHandler(w http.ResponseWriter, r *http.Request) {
	info := envInfo{
		Port:         os.Getenv(portEnv),
		BuildTimeSet: effectiveBuildTime() != "",
		DeployIdSet:  os.Getenv("DEPLOY_ID") != "",
	}
	if v := os.Getenv("GO_ENV"); v != "" {
		info.GoEnv = v
	}
	if bt := effectiveBuildTime(); bt != "" {
		info.BuildTime = bt
	}
	if v := os.Getenv("DEPLOY_ID"); v != "" {
		info.DeployId = v
	}
	writeJSON(w, http.StatusOK, info)
}

func headersHandler(w http.ResponseWriter, r *http.Request) {
	headers := map[string]any{}
	for k, v := range r.Header {
		headers[k] = v
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"headers": headers,
		"ip":      clientIP(r),
	})
}

func ipHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ip": clientIP(r),
	})
}

func main() {
	port := os.Getenv(portEnv)
	if port == "" {
		port = defaultPort
	}

	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/version", versionHandler)
	http.HandleFunc("/echo", echoHandler)
	http.HandleFunc("/config", configHandler)
	http.HandleFunc("/headers", headersHandler)
	http.HandleFunc("/ip", ipHandler)

	addr := ":" + port
	log.Printf("Server running on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
