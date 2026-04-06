package handler

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/ccexec_view/server/db"
	"github.com/ccexec_view/server/model"
	"github.com/google/uuid"
)

// writeHookResponse writes the standard {"continue": true} response for hooks.
func writeHookResponse(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"continue": true})
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// decodeHook reads and parses the hook event from the request body.
func decodeHook(r *http.Request) (*model.HookEvent, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()

	var event model.HookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, err
	}
	return &event, nil
}

// parseAgentInput parses tool_input JSON to extract subagent_type and prompt.
func parseAgentInput(toolInput json.RawMessage) (agentType, prompt string) {
	if toolInput == nil {
		return "", ""
	}
	var parsed struct {
		Type   string `json:"type"`
		Prompt string `json:"prompt"`
	}
	if err := json.Unmarshal(toolInput, &parsed); err != nil {
		return "", ""
	}
	return parsed.Type, parsed.Prompt
}

// PreToolUse handles the PreToolUse hook event.
func PreToolUse(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("PreToolUse: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		// Update session activity
		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
		}

		// Create tool call record
		toolCallID := uuid.New().String()
		subagentID := ""
		if event.AgentID != "" {
			subagentID = event.AgentID
		}

		err = db.InsertToolCall(sqlDB, toolCallID, event.SessionID, subagentID, event.ToolName, event.ToolInput)
		if err != nil {
			log.Printf("PreToolUse: failed to insert tool call: %v", err)
		}

		// If this is an Agent tool call, create a subagent record
		if event.ToolName == "Agent" || event.ToolName == "agent" {
			agentType, prompt := parseAgentInput(event.ToolInput)
			subagentID := uuid.New().String()
			if agentType == "" {
				agentType = "subagent"
			}
			if event.AgentType != "" {
				agentType = event.AgentType
			}
			err = db.InsertSubagent(sqlDB, subagentID, event.SessionID, agentType, prompt)
			if err != nil {
				log.Printf("PreToolUse: failed to insert subagent: %v", err)
			}
		}

		writeHookResponse(w)
	}
}

// PostToolUse handles the PostToolUse hook event.
func PostToolUse(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("PostToolUse: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
		}

		output := ""
		if event.ToolOutput != nil {
			output = string(event.ToolOutput)
		}

		// Limit output stored to 10KB to prevent db bloat
		if len(output) > 10240 {
			output = output[:10240] + "...[truncated]"
		}

		err = db.UpdateToolCallEnd(sqlDB, event.SessionID, event.ToolName, output, "success", 0)
		if err != nil {
			log.Printf("PostToolUse: failed to update tool call: %v", err)
		}

		writeHookResponse(w)
	}
}

// PostToolUseFailure handles the PostToolUseFailure hook event.
func PostToolUseFailure(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("PostToolUseFailure: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
		}

		output := ""
		if event.Message != "" {
			output = event.Message
		} else if event.ToolOutput != nil {
			output = string(event.ToolOutput)
		}

		err = db.UpdateToolCallEnd(sqlDB, event.SessionID, event.ToolName, output, "error", 0)
		if err != nil {
			log.Printf("PostToolUseFailure: failed to update tool call: %v", err)
		}

		writeHookResponse(w)
	}
}

// SessionStart handles the SessionStart hook event.
func SessionStart(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("SessionStart: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		sessionID := event.SessionID
		if sessionID == "" {
			sessionID = uuid.New().String()
		}

		projectPath := event.Cwd
		if projectPath == "" {
			projectPath = event.TranscriptPath
		}

		sessionModel := ""
		if event.AgentType != "" {
			sessionModel = event.AgentType
		}

		err = db.InsertSession(sqlDB, sessionID, projectPath, sessionModel)
		if err != nil {
			log.Printf("SessionStart: failed to insert session: %v", err)
		}

		writeHookResponse(w)
	}
}

// SessionEnd handles the SessionEnd hook event.
func SessionEnd(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("SessionEnd: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			err = db.UpdateSessionEnd(sqlDB, event.SessionID)
			if err != nil {
				log.Printf("SessionEnd: failed to update session: %v", err)
			}
		}

		writeHookResponse(w)
	}
}

// SubagentStart handles subagent start events.
func SubagentStart(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("SubagentStart: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
		}

		// If we have agent_id, this is a subagent start that was not caught by PreToolUse
		// (e.g., session_start for a subagent). Create a subagent record.
		if event.AgentID != "" {
			agentType := event.AgentType
			if agentType == "" {
				agentType = "subagent"
			}
			prompt := event.Prompt
			if prompt == "" && event.Message != "" {
				prompt = event.Message
			}
			err = db.InsertSubagent(sqlDB, event.AgentID, event.SessionID, agentType, prompt)
			if err != nil {
				log.Printf("SubagentStart: failed to insert subagent: %v", err)
			}
		}

		writeHookResponse(w)
	}
}

// SubagentStop handles subagent stop events.
func SubagentStop(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("SubagentStop: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
		}

		if event.AgentID != "" {
			status := "completed"
			resultSummary := ""
			if event.Message != "" {
				resultSummary = event.Message
			}

			// Truncate result summary
			if len(resultSummary) > 5000 {
				resultSummary = resultSummary[:5000] + "...[truncated]"
			}

			err = db.UpdateSubagentEnd(sqlDB, event.AgentID, status, resultSummary)
			if err != nil {
				log.Printf("SubagentStop: failed to update subagent: %v", err)
			}
		}

		writeHookResponse(w)
	}
}

// UserPromptSubmit handles user prompt submission events.
func UserPromptSubmit(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("UserPromptSubmit: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
		}

		content := event.Message
		if content == "" {
			content = event.Prompt
		}

		if content != "" && event.SessionID != "" {
			err = db.InsertMessage(sqlDB, event.SessionID, "", "user", content)
			if err != nil {
				log.Printf("UserPromptSubmit: failed to insert message: %v", err)
			}
		}

		writeHookResponse(w)
	}
}

// TaskCreated handles task creation events.
func TaskCreated(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("TaskCreated: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
		}

		subject := event.Title
		if subject == "" && event.Message != "" {
			subject = event.Message
		}

		if subject != "" && event.SessionID != "" {
			subagentID := ""
			if event.AgentID != "" {
				subagentID = event.AgentID
			}
			err = db.InsertTask(sqlDB, event.SessionID, subagentID, subject)
			if err != nil {
				log.Printf("TaskCreated: failed to insert task: %v", err)
			}
		}

		writeHookResponse(w)
	}
}

// TaskCompleted handles task completion events.
func TaskCompleted(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("TaskCompleted: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
		}

		subject := event.Title
		if subject == "" && event.Message != "" {
			subject = event.Message
		}

		if subject != "" && event.SessionID != "" {
			err = db.UpdateTaskStatusBySubject(sqlDB, event.SessionID, subject, "completed")
			if err != nil {
				log.Printf("TaskCompleted: failed to update task: %v", err)
			}
		}

		writeHookResponse(w)
	}
}

// Stop handles stop events.
func Stop(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("Stop: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)

			// If stop hook is active, insert a notification
			if event.StopHookActive {
				_ = db.InsertNotification(sqlDB, event.SessionID, "stop", "Stop Requested", "A stop was requested for this session")
			}
		}

		writeHookResponse(w)
	}
}

// StopFailure handles stop failure events.
func StopFailure(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("StopFailure: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)
			_ = db.InsertNotification(sqlDB, event.SessionID, "error", "Stop Failed", event.Message)
		}

		writeHookResponse(w)
	}
}

// Notification handles notification events.
func Notification(sqlDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := decodeHook(r)
		if err != nil {
			log.Printf("Notification: failed to decode: %v", err)
			writeHookResponse(w)
			return
		}

		if event.SessionID != "" {
			_ = db.UpdateSessionActivity(sqlDB, event.SessionID)

			notifType := event.NotificationType
			if notifType == "" {
				notifType = "info"
			}

			title := event.Title
			if title == "" {
				title = "Notification"
			}

			message := event.Message
			if message == "" {
				message = event.Prompt
			}

			_ = db.InsertNotification(sqlDB, event.SessionID, notifType, title, message)
		}

		writeHookResponse(w)
	}
}
