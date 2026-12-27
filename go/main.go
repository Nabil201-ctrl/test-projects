package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// buildTime is injected at build time via -ldflags '-X main.buildTime=...'.
var buildTime string

const (
	appName       = "deplogram-test-go"
	version       = "1.1.0"
	runtime       = "Go"
	portEnv       = "PORT"
	buildTimeEnv  = "BUILD_TIMESTAMP"
	deployIDEnv   = "DEPLOY_ID"
	envEnv        = "GO_ENV"
	defaultPort   = "8080"
	readTimeout   = 10 * time.Second
	writeTimeout  = 10 * time.Second
	idleTimeout   = 120 * time.Second
	shutdownGrace = 10 * time.Second
)

var startTime = time.Now()

func requestID() string {
	b := make([]byte, 8)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", b)
}

type metrics struct {
	mu          sync.Mutex
	byMethod    map[string]uint64
	byPath      map[string]uint64
	byStatus    map[string]uint64
	errorsTotal uint64
	active      int64
}

func newMetrics() *metrics {
	return &metrics{
		byMethod: make(map[string]uint64),
		byPath:   make(map[string]uint64),
		byStatus: make(map[string]uint64),
	}
}

func (m *metrics) incMethod(method string) {
	m.mu.Lock()
	m.byMethod[method]++
	m.mu.Unlock()
}

func (m *metrics) incPath(path string) {
	m.mu.Lock()
	m.byPath[path]++
	m.mu.Unlock()
}

func (m *metrics) incStatus(code int) {
	m.mu.Lock()
	m.byStatus[fmt.Sprintf("%d", code)]++
	m.mu.Unlock()
}

func (m *metrics) snapshot() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return map[string]any{
		"total":          atomic.LoadUint64(&requestsTotal),
		"byMethod":       copyMap(m.byMethod),
		"byPath":         copyMap(m.byPath),
		"byStatus":       copyMap(m.byStatus),
		"errors":         atomic.LoadUint64(&m.errorsTotal),
		"activeRequests": atomic.LoadInt64(&m.active),
	}
}

func copyMap(src map[string]uint64) map[string]uint64 {
	dst := make(map[string]uint64, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

var (
	metricsRegistry = newMetrics()
	requestsTotal   uint64
	logger          = slog.New(slog.NewJSONHandler(os.Stdout, nil))
)

func nowISO() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
}

func effectiveBuildTime() string {
	if buildTime != "" {
		return buildTime
	}
	return os.Getenv(buildTimeEnv)
}

func clientIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.Header.Get("X-Real-IP")
	}
	if ip == "" {
		ip = r.RemoteAddr
		if idx := strings.LastIndex(ip, ":"); idx >= 0 {
			ip = ip[:idx]
		}
	}
	if parts := strings.Split(ip, ","); len(parts) > 0 {
		ip = strings.TrimSpace(parts[0])
	}
	if ip == "" {
		return "unknown"
	}
	return ip
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func baseResponse(r *http.Request, requestID string, extra map[string]any) map[string]any {
	resp := map[string]any{
		"message":   fmt.Sprintf("%s Test App", runtime),
		"runtime":   runtime,
		"version":   version,
		"path":      r.URL.Path,
		"method":    r.Method,
		"timestamp": nowISO(),
		"buildTime": effectiveBuildTime(),
		"deployId":  os.Getenv(deployIDEnv),
		"requestId": requestID,
	}
	for k, v := range extra {
		resp[k] = v
	}
	return resp
}

func logAttrs(args ...any) []any {
	attrs := make([]any, 0, len(args))
	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			attrs = append(attrs, args[i], args[i+1])
		}
	}
	return attrs
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered",
					append([]any{"path", r.URL.Path, "method", r.Method, "recover", fmt.Sprintf("%v", rec)}, logAttrs()...)...)
				writeJSON(w, http.StatusInternalServerError, map[string]any{
					"error":     "internal server error",
					"requestId": r.Header.Get("X-Request-ID"),
					"timestamp": nowISO(),
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get("X-Request-ID")
		if rid == "" {
			rid = requestID()
		}
		w.Header().Set("X-Request-ID", rid)
		r.Header.Set("X-Request-ID", rid)
		next.ServeHTTP(w, r)
	})
}

func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddUint64(&requestsTotal, 1)
		atomic.AddInt64(&metricsRegistry.active, 1)
		defer atomic.AddInt64(&metricsRegistry.active, -1)
		method := r.Method
		switch method {
		case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
		default:
			method = "OTHER"
		}
		metricsRegistry.incMethod(method)
		path := r.URL.Path
		if strings.HasPrefix(path, "/api/tasks/") {
			path = "/api/tasks/:id"
		} else if _, ok := routes[path]; !ok && path != "/api/tasks" && path != "/api/stats" {
			path = "/not-found"
		}
		metricsRegistry.incPath(path)
		record := &statusRecorder{ResponseWriter: w}
		start := time.Now()
		next.ServeHTTP(record, r)
		status := record.status
		if status == 0 {
			status = http.StatusOK
		}
		metricsRegistry.incStatus(status)
		if status >= 500 {
			atomic.AddUint64(&metricsRegistry.errorsTotal, 1)
		}
		duration := time.Since(start)
		logger.Info("request completed",
			"requestId", r.Header.Get("X-Request-ID"),
			"method", r.Method,
			"path", r.URL.Path,
			"durationMs", float64(duration.Microseconds())/1000.0,
		)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Request-ID")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func timeoutMiddleware(next http.Handler) http.Handler {
	// The standard handler synchronizes timeout responses with late writes.
	return http.TimeoutHandler(next, readTimeout, `{"error":"request timeout"}`)
}

func validateConfig() error {
	port := os.Getenv(portEnv)
	if port == "" {
		port = defaultPort
	}
	value, err := strconv.Atoi(port)
	if err != nil || value < 1 || value > 65535 {
		return fmt.Errorf("PORT must be an integer between 1 and 65535")
	}
	return nil
}

type healthResp struct {
	Status    string  `json:"status"`
	Runtime   string  `json:"runtime"`
	Version   string  `json:"version"`
	Timestamp string  `json:"timestamp"`
	UptimeMs  float64 `json:"uptimeMs"`
	RequestID string  `json:"requestId"`
}

type liveResp struct {
	Status    string `json:"status"`
	Runtime   string `json:"runtime"`
	Timestamp string `json:"timestamp"`
	RequestID string `json:"requestId"`
}

type readyResp struct {
	Status    string  `json:"status"`
	Runtime   string  `json:"runtime"`
	Version   string  `json:"version"`
	Timestamp string  `json:"timestamp"`
	UptimeMs  float64 `json:"uptimeMs"`
	RequestID string  `json:"requestId"`
}

type versionResp struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Runtime   string `json:"runtime"`
	BuildTime string `json:"buildTime"`
	DeployID  string `json:"deployId"`
	RequestID string `json:"requestId"`
}

type configResp struct {
	Port             string `json:"port"`
	Env              string `json:"env,omitempty"`
	BuildTimeSet     bool   `json:"buildTimeSet"`
	DeployIdSet      bool   `json:"deployIdSet"`
	BuildTime        string `json:"buildTime,omitempty"`
	DeployId         string `json:"deployId,omitempty"`
	RequestTimeoutMs int64  `json:"requestTimeoutMs"`
	RequestID        string `json:"requestId"`
}

type echoResp struct {
	Method    string              `json:"method"`
	Path      string              `json:"path"`
	Query     map[string][]string `json:"query"`
	Headers   http.Header         `json:"headers"`
	Body      any                 `json:"body"`
	IP        string              `json:"ip"`
	RequestID string              `json:"requestId"`
}

type metricsResp struct {
	Runtime   string         `json:"runtime"`
	Version   string         `json:"version"`
	Timestamp string         `json:"timestamp"`
	UptimeMs  float64        `json:"uptimeMs"`
	Requests  map[string]any `json:"requests"`
	Errors    map[string]any `json:"errors"`
	BuildTime string         `json:"buildTime"`
	DeployID  string         `json:"deployId"`
	RequestID string         `json:"requestId"`
}

type ipResp struct {
	IP        string `json:"ip"`
	RequestID string `json:"requestId"`
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, baseResponse(r, r.Header.Get("X-Request-ID"), nil))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResp{
		Status:    "ok",
		Runtime:   runtime,
		Version:   version,
		Timestamp: nowISO(),
		UptimeMs:  float64(time.Since(startTime).Milliseconds()),
		RequestID: r.Header.Get("X-Request-ID"),
	})
}

func liveHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, liveResp{
		Status:    "alive",
		Runtime:   runtime,
		Timestamp: nowISO(),
		RequestID: r.Header.Get("X-Request-ID"),
	})
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, readyResp{
		Status:    "ready",
		Runtime:   runtime,
		Version:   version,
		Timestamp: nowISO(),
		UptimeMs:  float64(time.Since(startTime).Milliseconds()),
		RequestID: r.Header.Get("X-Request-ID"),
	})
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, versionResp{
		Name:      appName,
		Version:   version,
		Runtime:   runtime,
		BuildTime: effectiveBuildTime(),
		DeployID:  os.Getenv(deployIDEnv),
		RequestID: r.Header.Get("X-Request-ID"),
	})
}

func configHandler(w http.ResponseWriter, r *http.Request) {
	info := map[string]any{
		"port":             os.Getenv(portEnv),
		"buildTimeSet":     effectiveBuildTime() != "",
		"deployIdSet":      os.Getenv(deployIDEnv) != "",
		"requestTimeoutMs": readTimeout.Milliseconds(),
		"requestId":        r.Header.Get("X-Request-ID"),
	}
	if v := os.Getenv(envEnv); v != "" {
		info["env"] = v
	}
	if bt := effectiveBuildTime(); bt != "" {
		info["buildTime"] = bt
	}
	if v := os.Getenv(deployIDEnv); v != "" {
		info["deployId"] = v
	}
	writeJSON(w, http.StatusOK, info)
}

func headersHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"headers":   r.Header,
		"ip":        clientIP(r),
		"requestId": r.Header.Get("X-Request-ID"),
	})
}

func ipHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, ipResp{
		IP:        clientIP(r),
		RequestID: r.Header.Get("X-Request-ID"),
	})
}

func echoHandler(w http.ResponseWriter, r *http.Request) {
	body := map[string]any{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	writeJSON(w, http.StatusOK, echoResp{
		Method:    r.Method,
		Path:      r.URL.Path,
		Query:     r.URL.Query(),
		Headers:   r.Header,
		Body:      body,
		IP:        clientIP(r),
		RequestID: r.Header.Get("X-Request-ID"),
	})
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, metricsResp{
		Runtime:   runtime,
		Version:   version,
		Timestamp: nowISO(),
		UptimeMs:  float64(time.Since(startTime).Milliseconds()),
		Requests: map[string]any{
			"total":          atomic.LoadUint64(&requestsTotal),
			"byMethod":       metricsRegistry.snapshotMap("byMethod"),
			"byPath":         metricsRegistry.snapshotMap("byPath"),
			"byStatus":       metricsRegistry.snapshotMap("byStatus"),
			"activeRequests": atomic.LoadInt64(&metricsRegistry.active),
		},
		Errors: map[string]any{
			"total": atomic.LoadUint64(&metricsRegistry.errorsTotal),
		},
		BuildTime: effectiveBuildTime(),
		DeployID:  os.Getenv(deployIDEnv),
		RequestID: r.Header.Get("X-Request-ID"),
	})
}

func (m *metrics) snapshotMap(kind string) map[string]uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch kind {
	case "byMethod":
		return copyMap(m.byMethod)
	case "byPath":
		return copyMap(m.byPath)
	case "byStatus":
		return copyMap(m.byStatus)
	}
	return nil
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]any{
		"error":     "not found",
		"path":      r.URL.Path,
		"requestId": r.Header.Get("X-Request-ID"),
	})
}

var routes = map[string]http.HandlerFunc{
	"/":        rootHandler,
	"/health":  healthHandler,
	"/live":    liveHandler,
	"/ready":   readyHandler,
	"/version": versionHandler,
	"/config":  configHandler,
	"/headers": headersHandler,
	"/ip":      ipHandler,
	"/echo":    echoHandler,
	"/metrics": metricsHandler,
}

func router(w http.ResponseWriter, r *http.Request) {
	if h, ok := routes[r.URL.Path]; ok {
		h(w, r)
		return
	}
	notFoundHandler(w, r)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *statusRecorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func newHandler() http.Handler {
	tasks := newTaskStore()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tasks", tasks.handleTasks)
	mux.HandleFunc("/api/tasks/", tasks.handleTask)
	mux.HandleFunc("/api/stats", tasks.handleStats)
	mux.HandleFunc("/", router)
	return requestIDMiddleware(metricsMiddleware(recoveryMiddleware(
		timeoutMiddleware(corsMiddleware(http.MaxBytesHandler(mux, maxRequestBody))),
	)))
}

func main() {
	if err := validateConfig(); err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	port := os.Getenv(portEnv)
	if port == "" {
		port = defaultPort
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      newHandler(),
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}

	idleConnsClosed := make(chan struct{})
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		logger.Info("shutting down gracefully")
		ctx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("server shutdown error", "error", err)
		}
		close(idleConnsClosed)
	}()

	logger.Info("server running", "port", port, "version", version, "runtime", runtime, "buildTime", effectiveBuildTime())
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
	<-idleConnsClosed
	logger.Info("server stopped")
}
