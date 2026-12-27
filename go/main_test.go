package main

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestExistingDeploymentEndpoints(t *testing.T) {
	handler := newHandler()
	for _, path := range []string{"/", "/health", "/ready", "/live", "/version", "/config", "/headers", "/ip", "/echo", "/metrics", "/api/stats"} {
		response := callAPI(handler, http.MethodGet, path, "")
		if response.Code != http.StatusOK || response.Header().Get("X-Request-ID") == "" {
			t.Errorf("%s: %d", path, response.Code)
		}
	}
	if response := callAPI(handler, http.MethodGet, "/not-a-route", ""); response.Code != http.StatusNotFound {
		t.Fatalf("unknown endpoint: %d", response.Code)
	}
}

func TestRequestStatusMetricsAndBoundedPathLabels(t *testing.T) {
	handler := newHandler()
	before := metricsRegistry.snapshotMap("byStatus")["404"]
	for index := 0; index < 5; index++ {
		callAPI(handler, http.MethodGet, "/api/tasks/missing-"+string(rune('a'+index)), "")
	}
	after := metricsRegistry.snapshotMap("byStatus")["404"]
	if after-before != 5 {
		t.Fatalf("expected five recorded 404s; got %d", after-before)
	}
	for path := range metricsRegistry.snapshotMap("byPath") {
		if path == "/api/tasks/missing-a" {
			t.Fatal("metrics must group dynamic task IDs")
		}
	}
}

func TestRecoveryAndCORS(t *testing.T) {
	before := atomic.LoadUint64(&metricsRegistry.errorsTotal)
	handler := requestIDMiddleware(metricsMiddleware(recoveryMiddleware(timeoutMiddleware(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("synthetic test panic") }),
	))))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusInternalServerError || atomic.LoadUint64(&metricsRegistry.errorsTotal)-before != 1 {
		t.Fatalf("panic must become one counted HTTP 500, got %d", response.Code)
	}
	response = callAPI(newHandler(), http.MethodOptions, "/api/tasks", "")
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("CORS preflight failed")
	}
}

func TestValidatePort(t *testing.T) {
	for _, port := range []string{"", "1", "8080", "65535"} {
		t.Setenv("PORT", port)
		if err := validateConfig(); err != nil {
			t.Errorf("%q must be accepted: %v", port, err)
		}
	}
	for _, port := range []string{"0", "-1", "65536", "bad"} {
		t.Setenv("PORT", port)
		if err := validateConfig(); err == nil {
			t.Errorf("%q must be rejected", port)
		}
	}
}
