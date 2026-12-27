package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	maxTasks       = 1000
	maxRequestBody = 64 << 10
)

type task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type taskStore struct {
	mu    sync.RWMutex
	tasks map[string]task
}

func newTaskStore() *taskStore {
	return &taskStore{tasks: make(map[string]task)}
}

var errTaskLimit = errors.New("task limit reached")

func (s *taskStore) create(title, description string) (task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.tasks) >= maxTasks {
		return task{}, errTaskLimit
	}
	now := time.Now().UTC()
	item := task{ID: requestID(), Title: title, Description: description, CreatedAt: now, UpdatedAt: now}
	s.tasks[item.ID] = item
	return item, nil
}

func (s *taskStore) get(id string) (task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.tasks[id]
	return item, ok
}

func (s *taskStore) update(id string, title, description *string, completed *bool) (task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.tasks[id]
	if !ok {
		return task{}, false
	}
	if title != nil {
		item.Title = *title
	}
	if description != nil {
		item.Description = *description
	}
	if completed != nil {
		item.Completed = *completed
	}
	item.UpdatedAt = time.Now().UTC()
	s.tasks[id] = item
	return item, true
}

func (s *taskStore) remove(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		return false
	}
	delete(s.tasks, id)
	return true
}

func (s *taskStore) list(search string, completed *bool, offset, limit int) ([]task, int) {
	s.mu.RLock()
	items := make([]task, 0, len(s.tasks))
	for _, item := range s.tasks {
		if completed != nil && item.Completed != *completed {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(item.Title+" "+item.Description), search) {
			continue
		}
		items = append(items, item)
	}
	s.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID < items[j].ID
		}
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	total := len(items)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return items[offset:end], total
}

func apiError(w http.ResponseWriter, r *http.Request, status int, message string) {
	writeJSON(w, status, map[string]any{"error": message, "requestId": r.Header.Get("X-Request-ID")})
}

func decodeTaskBody(w http.ResponseWriter, r *http.Request, value any) bool {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		apiError(w, r, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		var oversized *http.MaxBytesError
		if errors.As(err, &oversized) {
			apiError(w, r, http.StatusRequestEntityTooLarge, "JSON body exceeds 64 KiB")
		} else {
			apiError(w, r, http.StatusBadRequest, "Expected one JSON object with supported fields")
		}
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		var oversized *http.MaxBytesError
		if errors.As(err, &oversized) {
			apiError(w, r, http.StatusRequestEntityTooLarge, "JSON body exceeds 64 KiB")
		} else {
			apiError(w, r, http.StatusBadRequest, "Expected exactly one JSON object")
		}
		return false
	}
	return true
}

func validTaskText(title, description string) bool {
	return strings.TrimSpace(title) != "" && utf8.RuneCountInString(title) <= 200 &&
		utf8.RuneCountInString(description) <= 2000
}

func methodNotAllowed(w http.ResponseWriter, r *http.Request, allow string) {
	w.Header().Set("Allow", allow)
	apiError(w, r, http.StatusMethodNotAllowed, "method not allowed")
}

func (s *taskStore) handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		limit, offset := 20, 0
		var err error
		if raw := r.URL.Query().Get("limit"); raw != "" {
			limit, err = strconv.Atoi(raw)
			if err != nil || limit < 1 || limit > 100 {
				apiError(w, r, http.StatusBadRequest, "limit must be between 1 and 100")
				return
			}
		}
		if raw := r.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 {
				apiError(w, r, http.StatusBadRequest, "offset must be non-negative")
				return
			}
		}
		var completed *bool
		if raw, present := r.URL.Query()["completed"]; present {
			if len(raw) != 1 || (raw[0] != "true" && raw[0] != "false") {
				apiError(w, r, http.StatusBadRequest, "completed must be true or false")
				return
			}
			value := raw[0] == "true"
			completed = &value
		}
		search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		if utf8.RuneCountInString(search) > 200 {
			apiError(w, r, http.StatusBadRequest, "search must not exceed 200 characters")
			return
		}
		items, total := s.list(search, completed, offset, limit)
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
	case http.MethodPost:
		var input struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		}
		if !decodeTaskBody(w, r, &input) {
			return
		}
		input.Title = strings.TrimSpace(input.Title)
		if !validTaskText(input.Title, input.Description) {
			apiError(w, r, http.StatusBadRequest, "title is required (max 200 characters); description max 2000 characters")
			return
		}
		item, err := s.create(input.Title, input.Description)
		if err != nil {
			apiError(w, r, http.StatusConflict, "demo task limit reached; delete tasks before adding more")
			return
		}
		w.Header().Set("Location", "/api/tasks/"+item.ID)
		writeJSON(w, http.StatusCreated, item)
	default:
		methodNotAllowed(w, r, "GET, POST")
	}
}

func (s *taskStore) handleTask(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	if id == "" || strings.Contains(id, "/") {
		notFoundHandler(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		item, ok := s.get(id)
		if !ok {
			notFoundHandler(w, r)
			return
		}
		writeJSON(w, http.StatusOK, item)
	case http.MethodPatch:
		var input struct {
			Title       *string `json:"title"`
			Description *string `json:"description"`
			Completed   *bool   `json:"completed"`
		}
		if !decodeTaskBody(w, r, &input) {
			return
		}
		if input.Title == nil && input.Description == nil && input.Completed == nil {
			apiError(w, r, http.StatusBadRequest, "provide title, description or completed")
			return
		}
		if input.Title != nil {
			value := strings.TrimSpace(*input.Title)
			input.Title = &value
			if !validTaskText(value, "") {
				apiError(w, r, http.StatusBadRequest, "title must contain 1 to 200 characters")
				return
			}
		}
		if input.Description != nil && utf8.RuneCountInString(*input.Description) > 2000 {
			apiError(w, r, http.StatusBadRequest, "description must not exceed 2000 characters")
			return
		}
		item, ok := s.update(id, input.Title, input.Description, input.Completed)
		if !ok {
			notFoundHandler(w, r)
			return
		}
		writeJSON(w, http.StatusOK, item)
	case http.MethodDelete:
		if !s.remove(id) {
			notFoundHandler(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		methodNotAllowed(w, r, "GET, PATCH, DELETE")
	}
}

func (s *taskStore) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, r, "GET")
		return
	}
	s.mu.RLock()
	total, completed := len(s.tasks), 0
	for _, item := range s.tasks {
		if item.Completed {
			completed++
		}
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"tasks":       map[string]int{"total": total, "completed": completed, "pending": total - completed, "capacity": maxTasks},
		"persistence": "in-memory; tasks reset on restart or deployment",
		"uptimeMs":    time.Since(startTime).Milliseconds(),
		"version":     version,
	})
}
