package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ccexec_view/server/db"
	"github.com/ccexec_view/server/model"
	"github.com/go-chi/chi/v5"
)

// SetupRouter creates the chi router with all API and hook routes.
func SetupRouter(sqlDB *sql.DB, devMode bool, middlewares ...func(http.Handler) http.Handler) *chi.Mux {
	r := chi.NewRouter()

	// Add provided middlewares (e.g., Logger)
	for _, mw := range middlewares {
		r.Use(mw)
	}

	// CORS middleware
	r.Use(corsMiddleware)

	// Health and setup
	r.Get("/api/health", HealthCheck)
	r.Get("/api/setup", SetupInfo(sqlDB))

	// Session API
	r.Get("/api/sessions", ListSessionsHandler(sqlDB))
	r.Get("/api/sessions/{id}", GetSessionHandler(sqlDB))
	r.Get("/api/sessions/{id}/tool-calls", GetToolCallsHandler(sqlDB))
	r.Get("/api/sessions/{id}/subagents", GetSubagentsHandler(sqlDB))
	r.Get("/api/sessions/{id}/timeline", GetTimelineHandler(sqlDB))
	r.Get("/api/sessions/{id}/messages", GetMessagesHandler(sqlDB))
	r.Get("/api/sessions/{id}/tasks", GetTasksHandler(sqlDB))

	// Hook endpoints
	r.Post("/hook/pre-tool-use", PreToolUse(sqlDB))
	r.Post("/hook/post-tool-use", PostToolUse(sqlDB))
	r.Post("/hook/post-tool-use-failure", PostToolUseFailure(sqlDB))
	r.Post("/hook/session-start", SessionStart(sqlDB))
	r.Post("/hook/session-end", SessionEnd(sqlDB))
	r.Post("/hook/subagent-start", SubagentStart(sqlDB))
	r.Post("/hook/subagent-stop", SubagentStop(sqlDB))
	r.Post("/hook/user-prompt-submit", UserPromptSubmit(sqlDB))
	r.Post("/hook/task-created", TaskCreated(sqlDB))
	r.Post("/hook/task-completed", TaskCompleted(sqlDB))
	r.Post("/hook/stop", Stop(sqlDB))
	r.Post("/hook/stop-failure", StopFailure(sqlDB))
	r.Post("/hook/notification", Notification(sqlDB))

	// Static file serving or reverse proxy
	if devMode {
		r.HandleFunc("/*", devProxy)
	} else {
		staticFileServer(r)
	}

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// HealthCheck returns server health status.
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// SetupInfo returns the hooks configuration JSON.
func SetupInfo(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		port := os.Getenv("CCEXEC_PORT")
		if port == "" {
			port = "9090"
		}
		baseURL := "http://localhost:" + port

		h := func(path string) map[string]interface{} {
			return map[string]interface{}{
				"type":    "http",
				"url":     baseURL + "/hook" + path,
				"timeout": 5,
			}
		}

		hooksConfig := map[string]interface{}{
			"hooks": map[string]interface{}{
				"SessionStart":       []interface{}{map[string]interface{}{"hooks": []interface{}{h("/session-start")}}},
				"SessionEnd":         []interface{}{map[string]interface{}{"hooks": []interface{}{h("/session-end")}}},
				"PreToolUse":         []interface{}{map[string]interface{}{"matcher": ".*", "hooks": []interface{}{h("/pre-tool-use")}}},
				"PostToolUse":        []interface{}{map[string]interface{}{"matcher": ".*", "hooks": []interface{}{h("/post-tool-use")}}},
				"PostToolUseFailure": []interface{}{map[string]interface{}{"matcher": ".*", "hooks": []interface{}{h("/post-tool-use-failure")}}},
				"SubagentStart":      []interface{}{map[string]interface{}{"hooks": []interface{}{h("/subagent-start")}}},
				"SubagentStop":       []interface{}{map[string]interface{}{"hooks": []interface{}{h("/subagent-stop")}}},
				"Stop":               []interface{}{map[string]interface{}{"hooks": []interface{}{h("/stop")}}},
				"StopFailure":        []interface{}{map[string]interface{}{"hooks": []interface{}{h("/stop-failure")}}},
				"UserPromptSubmit":   []interface{}{map[string]interface{}{"hooks": []interface{}{h("/user-prompt-submit")}}},
				"Notification":       []interface{}{map[string]interface{}{"hooks": []interface{}{h("/notification")}}},
				"TaskCreated":        []interface{}{map[string]interface{}{"hooks": []interface{}{h("/task-created")}}},
				"TaskCompleted":      []interface{}{map[string]interface{}{"hooks": []interface{}{h("/task-completed")}}},
			},
		}

		writeJSON(w, http.StatusOK, hooksConfig)
	}
}

// ListSessionsHandler handles GET /api/sessions.
func ListSessionsHandler(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		statusFilter := r.URL.Query().Get("status")
		limitStr := r.URL.Query().Get("limit")
		limit := 50
		if limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
				limit = l
			}
		}

		sessions := db.ListSessions(sqlDB, statusFilter, limit)
		if sessions == nil {
			sessions = []model.Session{}
		}
		writeJSON(w, http.StatusOK, sessions)
	}
}

// GetSessionHandler handles GET /api/sessions/{id}.
func GetSessionHandler(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")
		if sessionID == "" {
			writeJSONError(w, http.StatusBadRequest, "session id is required")
			return
		}

		detail, err := db.GetSessionDetail(sqlDB, sessionID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "session not found")
			return
		}

		writeJSON(w, http.StatusOK, detail)
	}
}

// GetToolCallsHandler handles GET /api/sessions/{id}/tool-calls.
func GetToolCallsHandler(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")
		subagentID := r.URL.Query().Get("subagent_id")
		toolName := r.URL.Query().Get("tool_name")

		limit := 100
		if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
			limit = l
		}
		offset := 0
		if o, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && o >= 0 {
			offset = o
		}

		calls := db.GetToolCalls(sqlDB, sessionID, subagentID, toolName, limit, offset)
		if calls == nil {
			calls = []model.ToolCall{}
		}
		writeJSON(w, http.StatusOK, calls)
	}
}

// GetSubagentsHandler handles GET /api/sessions/{id}/subagents.
func GetSubagentsHandler(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")

		subagents := db.GetSubagents(sqlDB, sessionID)
		if subagents == nil {
			subagents = []model.Subagent{}
		}
		writeJSON(w, http.StatusOK, subagents)
	}
}

// GetTimelineHandler handles GET /api/sessions/{id}/timeline.
func GetTimelineHandler(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")

		limit := 100
		if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
			limit = l
		}
		offset := 0
		if o, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && o >= 0 {
			offset = o
		}

		events := db.GetTimeline(sqlDB, sessionID, limit, offset)
		if events == nil {
			events = []model.TimelineEvent{}
		}
		writeJSON(w, http.StatusOK, events)
	}
}

// GetMessagesHandler handles GET /api/sessions/{id}/messages.
func GetMessagesHandler(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")

		messages := db.GetMessages(sqlDB, sessionID)
		if messages == nil {
			messages = []model.Message{}
		}
		writeJSON(w, http.StatusOK, messages)
	}
}

// GetTasksHandler handles GET /api/sessions/{id}/tasks.
func GetTasksHandler(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")

		tasks := db.GetTasks(sqlDB, sessionID)
		if tasks == nil {
			tasks = []model.Task{}
		}
		writeJSON(w, http.StatusOK, tasks)
	}
}

// writeJSON writes a JSON response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeJSONError writes a JSON error response.
func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// devProxy reverse-proxies non-API requests to the Vite dev server.
func devProxy(w http.ResponseWriter, r *http.Request) {
	// Skip API and hook routes
	if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/hook/") {
		http.NotFound(w, r)
		return
	}

	target := "http://localhost:5173" + r.URL.Path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}

	proxyReq, err := http.NewRequest(r.Method, target, r.Body)
	if err != nil {
		http.Error(w, "proxy error", http.StatusBadGateway)
		return
	}

	for key, values := range r.Header {
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	client := &http.Client{}
	resp, err := client.Do(proxyReq)
	if err != nil {
		http.Error(w, "vite dev server not running", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(resp.StatusCode)
	_, _ = fmt.Fprintf(w, "%s", resp.Body)
}

// staticFileServer serves static files from ./web/dist with SPA fallback.
func staticFileServer(r *chi.Mux) {
	// Determine the web directory relative to the working directory
	webDir := "./web/dist"

	// Serve static assets
	fs := http.FileServer(http.Dir(webDir))

	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		// Skip API and hook routes
		if strings.HasPrefix(req.URL.Path, "/api/") || strings.HasPrefix(req.URL.Path, "/hook/") {
			http.NotFound(w, req)
			return
		}

		// Try to serve the file directly
		path := filepath.Clean(req.URL.Path)
		filePath := filepath.Join(webDir, path)
		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, req)
			return
		}

		// SPA fallback: serve index.html
		req.URL.Path = "/"
		fs.ServeHTTP(w, req)
	})
}
