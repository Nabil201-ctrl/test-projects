package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func callAPI(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestTaskLifecycle(t *testing.T) {
	handler := newHandler()
	created := callAPI(handler, http.MethodPost, "/api/tasks", `{"title":"  Test deployment  ","description":"Verify the webhook"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", created.Code, created.Body)
	}
	var item task
	if err := json.Unmarshal(created.Body.Bytes(), &item); err != nil {
		t.Fatal(err)
	}
	if item.ID == "" || item.Title != "Test deployment" || item.Completed || item.CreatedAt.IsZero() {
		t.Fatalf("unexpected task: %+v", item)
	}
	path := "/api/tasks/" + item.ID
	if created.Header().Get("Location") != path || created.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing location or request ID")
	}
	if response := callAPI(handler, http.MethodGet, path, ""); response.Code != http.StatusOK {
		t.Fatalf("get: %d", response.Code)
	}
	updated := callAPI(handler, http.MethodPatch, path, `{"completed":true,"title":"Deployment verified"}`)
	if updated.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", updated.Code, updated.Body)
	}
	if err := json.Unmarshal(updated.Body.Bytes(), &item); err != nil || !item.Completed || item.Title != "Deployment verified" {
		t.Fatalf("unexpected update: %+v %v", item, err)
	}
	stats := callAPI(handler, http.MethodGet, "/api/stats", "")
	if stats.Code != http.StatusOK || !strings.Contains(stats.Body.String(), `"completed":1`) {
		t.Fatalf("stats: %s", stats.Body)
	}
	if response := callAPI(handler, http.MethodDelete, path, ""); response.Code != http.StatusNoContent || response.Body.Len() != 0 {
		t.Fatalf("delete: %d %s", response.Code, response.Body)
	}
	if response := callAPI(handler, http.MethodGet, path, ""); response.Code != http.StatusNotFound {
		t.Fatalf("deleted task must be absent: %d", response.Code)
	}
}

func TestTaskSearchPaginationAndValidation(t *testing.T) {
	handler := newHandler()
	for _, title := range []string{"Deploy Go API", "Review webhook", "Deploy frontend"} {
		body, _ := json.Marshal(map[string]string{"title": title})
		if response := callAPI(handler, http.MethodPost, "/api/tasks", string(body)); response.Code != http.StatusCreated {
			t.Fatalf("seed task: %d", response.Code)
		}
	}
	response := callAPI(handler, http.MethodGet, "/api/tasks?q=DEPLOY&limit=1&offset=1&completed=false", "")
	var listing struct {
		Items []task `json:"items"`
		Total int    `json:"total"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &listing); err != nil || response.Code != http.StatusOK {
		t.Fatalf("list: %s (%v)", response.Body, err)
	}
	if listing.Total != 2 || len(listing.Items) != 1 || listing.Items[0].Title != "Deploy frontend" {
		t.Fatalf("unexpected page: %+v", listing)
	}
	for _, query := range []string{"limit=0", "limit=101", "limit=bad", "offset=-1", "completed=maybe", "completed=true&completed=false"} {
		if response := callAPI(handler, http.MethodGet, "/api/tasks?"+query, ""); response.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", query, response.Code)
		}
	}
	response = callAPI(handler, http.MethodGet, "/api/tasks?offset=9999", "")
	if !strings.Contains(response.Body.String(), `"items":[]`) {
		t.Fatalf("empty page must contain an array: %s", response.Body)
	}
}

func TestTaskRequestLimits(t *testing.T) {
	handler := newHandler()
	for _, body := range []string{
		`{`, `null`, `{"title":""}`, `{"title":"x","unknown":true}`,
		`{"title":"x"} {"title":"extra"}`, `{"title":123}`,
		`{"title":"` + strings.Repeat("x", 201) + `"}`,
	} {
		if response := callAPI(handler, http.MethodPost, "/api/tasks", body); response.Code != http.StatusBadRequest {
			t.Errorf("invalid body: expected 400, got %d", response.Code)
		}
	}
	oversized := `{"title":"x","description":"` + strings.Repeat("x", maxRequestBody) + `"}`
	if response := callAPI(handler, http.MethodPost, "/api/tasks", oversized); response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized: expected 413, got %d", response.Code)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":"x"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("missing JSON content type: %d", response.Code)
	}
	if response := callAPI(handler, http.MethodPut, "/api/tasks", ""); response.Code != http.StatusMethodNotAllowed || response.Header().Get("Allow") != "GET, POST" {
		t.Fatal("unsupported method must report Allow")
	}
	if response := callAPI(handler, http.MethodPatch, "/api/tasks/missing", `{}`); response.Code != http.StatusBadRequest {
		t.Fatalf("empty update: %d", response.Code)
	}
}

func TestConcurrentTaskStoreAndCapacity(t *testing.T) {
	store := newTaskStore()
	const workers = 64
	var group sync.WaitGroup
	for index := 0; index < workers; index++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			item, err := store.create("Task "+strconv.Itoa(index), "")
			if err != nil {
				t.Error(err)
				return
			}
			done := true
			store.update(item.ID, nil, nil, &done)
			if _, ok := store.get(item.ID); !ok {
				t.Error("created task missing")
			}
			store.list("", nil, 0, 20)
		}(index)
	}
	group.Wait()
	_, count := store.list("", nil, 0, maxTasks)
	if count != workers {
		t.Fatalf("expected %d tasks, got %d", workers, count)
	}
	for index := workers; index < maxTasks; index++ {
		if _, err := store.create(fmt.Sprintf("Task %d", index), ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.create("One too many", ""); err != errTaskLimit {
		t.Fatalf("expected capacity rejection, got %v", err)
	}
}
