package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"github.com/ccexec_view/server/model"
	"github.com/google/uuid"
)

// InsertSession creates a new session record.
func InsertSession(db *sql.DB, id, projectPath, sessionModel string) error {
	_, err := db.Exec(
		`INSERT INTO sessions (id, project_path, status, model) VALUES (?, ?, 'running', ?)`,
		id, projectPath, sessionModel,
	)
	return err
}

// UpdateSessionEnd marks a session as completed.
func UpdateSessionEnd(db *sql.DB, id string) error {
	_, err := db.Exec(
		`UPDATE sessions SET status = 'completed', ended_at = datetime('now'), last_activity_at = datetime('now') WHERE id = ?`,
		id,
	)
	return err
}

// UpdateSessionActivity updates the last_activity_at timestamp for a session.
func UpdateSessionActivity(db *sql.DB, id string) error {
	if id == "" {
		return nil
	}
	_, err := db.Exec(
		`UPDATE sessions SET last_activity_at = datetime('now') WHERE id = ?`,
		id,
	)
	return err
}

// InsertSubagent creates a new subagent record.
func InsertSubagent(db *sql.DB, id, sessionID, agentType, prompt string) error {
	_, err := db.Exec(
		`INSERT INTO subagents (id, session_id, type, prompt, status) VALUES (?, ?, ?, ?, 'running')`,
		id, sessionID, agentType, prompt,
	)
	return err
}

// UpdateSubagentEnd updates a subagent when it finishes.
func UpdateSubagentEnd(db *sql.DB, id, status, resultSummary string) error {
	_, err := db.Exec(
		`UPDATE subagents SET ended_at = datetime('now'), status = ?, result_summary = ? WHERE id = ?`,
		status, resultSummary, id,
	)
	return err
}

// InsertToolCall creates a new tool call record with status='pending'.
func InsertToolCall(db *sql.DB, id, sessionID, subagentID, toolName string, toolInput json.RawMessage) error {
	var inputStr string
	if toolInput != nil {
		inputStr = string(toolInput)
	}
	_, err := db.Exec(
		`INSERT INTO tool_calls (id, session_id, subagent_id, tool_name, tool_input, status, started_at) VALUES (?, ?, ?, ?, ?, 'pending', datetime('now'))`,
		id, sessionID, subagentID, toolName, inputStr,
	)
	return err
}

// UpdateToolCallEnd finds the most recent pending tool call matching session_id and tool_name
// and updates it with the result.
func UpdateToolCallEnd(db *sql.DB, sessionID, toolName, output string, status string, durationMs int64) error {
	// SQLite doesn't support UPDATE ... ORDER BY ... LIMIT, use subquery
	_, err := db.Exec(
		`UPDATE tool_calls SET ended_at = datetime('now'), tool_output = ?, status = ?, duration_ms = ? WHERE id = (SELECT id FROM tool_calls WHERE session_id = ? AND tool_name = ? AND status = 'pending' ORDER BY started_at DESC LIMIT 1)`,
		output, status, durationMs, sessionID, toolName,
	)
	return err
}

// UpdateToolCallEndByID updates a specific tool call by ID.
func UpdateToolCallEndByID(db *sql.DB, id, output, status string, durationMs int64) error {
	_, err := db.Exec(
		`UPDATE tool_calls SET ended_at = datetime('now'), tool_output = ?, status = ?, duration_ms = ? WHERE id = ?`,
		output, status, durationMs, id,
	)
	return err
}

// InsertMessage creates a new message record.
func InsertMessage(db *sql.DB, sessionID, subagentID, role, content string) error {
	id := uuid.New().String()
	_, err := db.Exec(
		`INSERT INTO messages (id, session_id, subagent_id, role, content) VALUES (?, ?, ?, ?, ?)`,
		id, sessionID, subagentID, role, content,
	)
	return err
}

// InsertNotification creates a new notification record.
func InsertNotification(db *sql.DB, sessionID, notifType, title, message string) error {
	id := uuid.New().String()
	_, err := db.Exec(
		`INSERT INTO notifications (id, session_id, type, title, message) VALUES (?, ?, ?, ?, ?)`,
		id, sessionID, notifType, title, message,
	)
	return err
}

// InsertTask creates a new task record.
func InsertTask(db *sql.DB, sessionID, subagentID, subject string) error {
	id := uuid.New().String()
	_, err := db.Exec(
		`INSERT INTO tasks (id, session_id, subagent_id, subject, status) VALUES (?, ?, ?, ?, 'pending')`,
		id, sessionID, subagentID, subject,
	)
	return err
}

// UpdateTaskStatus updates a task's status.
func UpdateTaskStatus(db *sql.DB, taskID, status string) error {
	completedAt := "NULL"
	if status == "completed" || status == "done" {
		completedAt = "datetime('now')"
	}
	if completedAt == "NULL" {
		_, err := db.Exec(
			`UPDATE tasks SET status = ? WHERE id = ?`,
			status, taskID,
		)
		return err
	}
	_, err := db.Exec(
		`UPDATE tasks SET status = ?, completed_at = datetime('now') WHERE id = ?`,
		status, taskID,
	)
	return err
}

// UpdateTaskStatusBySubject finds a task by session_id and subject and updates it.
func UpdateTaskStatusBySubject(db *sql.DB, sessionID, subject, status string) error {
	_, err := db.Exec(
		`UPDATE tasks SET status = ?, completed_at = datetime('now') WHERE session_id = ? AND subject = ? AND status != 'completed'`,
		status, sessionID, subject,
	)
	return err
}

// ListSessions returns sessions ordered by last_activity_at DESC.
func ListSessions(db *sql.DB, statusFilter string, limit int) []model.Session {
	if limit <= 0 {
		limit = 50
	}
	query := `SELECT id, project_path, started_at, COALESCE(ended_at, ''), COALESCE(last_activity_at, ''), status, model FROM sessions`
	var args []interface{}
	if statusFilter != "" {
		query += ` WHERE status = ?`
		args = append(args, statusFilter)
	}
	query += ` ORDER BY last_activity_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var sessions []model.Session
	for rows.Next() {
		var s model.Session
		if err := rows.Scan(&s.ID, &s.ProjectPath, &s.StartedAt, &s.EndedAt, &s.LastActivityAt, &s.Status, &s.Model); err != nil {
			log.Printf("ListSessions scan error: %v", err)
			continue
		}
		sessions = append(sessions, s)
	}
	return sessions
}

// GetSession returns a single session by ID.
func GetSession(db *sql.DB, id string) (*model.Session, error) {
	var s model.Session
	err := db.QueryRow(
		`SELECT id, project_path, started_at, COALESCE(ended_at, ''), COALESCE(last_activity_at, ''), status, model FROM sessions WHERE id = ?`,
		id,
	).Scan(&s.ID, &s.ProjectPath, &s.StartedAt, &s.EndedAt, &s.LastActivityAt, &s.Status, &s.Model)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetSessionDetail returns a session with all related data aggregated.
func GetSessionDetail(db *sql.DB, sessionID string) (*model.SessionDetail, error) {
	s, err := GetSession(db, sessionID)
	if err != nil {
		return nil, err
	}

	subagents := GetSubagents(db, sessionID)
	messages := GetMessages(db, sessionID)
	tasks := GetTasks(db, sessionID)
	toolCalls := GetToolCalls(db, sessionID, "", "", 0, 0)

	activeSubagentCount := 0
	for _, sa := range subagents {
		if sa.Status == "running" {
			activeSubagentCount++
		}
	}

	return &model.SessionDetail{
		Session:             *s,
		Subagents:           subagents,
		Messages:            messages,
		Tasks:               tasks,
		ToolCallCount:       len(toolCalls),
		ActiveSubagentCount: activeSubagentCount,
	}, nil
}

// GetToolCalls returns tool calls for a session with optional filters.
func GetToolCalls(db *sql.DB, sessionID, subagentID, toolName string, limit, offset int) []model.ToolCall {
	if limit <= 0 {
		limit = 100
	}

	query := `SELECT id, session_id, subagent_id, tool_name, tool_input, tool_output, status, started_at, ended_at, duration_ms FROM tool_calls WHERE session_id = ?`
	var args []interface{}
	args = append(args, sessionID)

	if subagentID != "" {
		query += ` AND subagent_id = ?`
		args = append(args, subagentID)
	}
	if toolName != "" {
		query += ` AND tool_name = ?`
		args = append(args, toolName)
	}

	query += ` ORDER BY started_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var calls []model.ToolCall
	for rows.Next() {
		var tc model.ToolCall
		var toolInput, toolOutput sql.NullString
		var subagentID sql.NullString
		var endedAt sql.NullString
		if err := rows.Scan(&tc.ID, &tc.SessionID, &subagentID, &tc.ToolName, &toolInput, &toolOutput, &tc.Status, &tc.StartedAt, &endedAt, &tc.DurationMs); err != nil {
			continue
		}
		if subagentID.Valid {
			tc.SubagentID = subagentID.String
		}
		if toolInput.Valid {
			tc.ToolInput = json.RawMessage(toolInput.String)
		}
		if toolOutput.Valid {
			tc.ToolOutput = json.RawMessage(toolOutput.String)
		}
		if endedAt.Valid {
			tc.EndedAt = endedAt.String
		}
		calls = append(calls, tc)
	}
	return calls
}

// GetSubagents returns subagents for a session with tool call counts.
func GetSubagents(db *sql.DB, sessionID string) []model.Subagent {
	rows, err := db.Query(
		`SELECT s.id, s.session_id, s.type, s.prompt, s.started_at, s.ended_at, s.status, s.result_summary,
		 COALESCE((SELECT COUNT(*) FROM tool_calls tc WHERE tc.subagent_id = s.id), 0) as tool_call_count
		 FROM subagents s WHERE s.session_id = ? ORDER BY s.started_at DESC`,
		sessionID,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var subagents []model.Subagent
	for rows.Next() {
		var sa model.Subagent
		var endedAt sql.NullString
		if err := rows.Scan(&sa.ID, &sa.SessionID, &sa.Type, &sa.Prompt, &sa.StartedAt, &endedAt, &sa.Status, &sa.ResultSummary, &sa.ToolCallCount); err != nil {
			continue
		}
		if endedAt.Valid {
			sa.EndedAt = endedAt.String
		}
		subagents = append(subagents, sa)
	}
	return subagents
}

// GetTimeline returns a chronologically ordered timeline of events for a session.
func GetTimeline(db *sql.DB, sessionID string, limit, offset int) []model.TimelineEvent {
	if limit <= 0 {
		limit = 100
	}

	// Union of all events ordered by timestamp
	query := `
	SELECT 'tool_call' as event_type, tc.started_at as event_ts, NULL, NULL, NULL, NULL,
	       tc.id, tc.session_id, tc.subagent_id, tc.tool_name, tc.tool_input, tc.tool_output, tc.status, tc.ended_at, tc.duration_ms
	FROM tool_calls tc
	WHERE tc.session_id = ?

	UNION ALL

	SELECT 'message' as event_type, m.created_at as event_ts, NULL, NULL, NULL, NULL,
	       m.id, m.session_id, m.subagent_id, m.role, m.content, NULL, NULL, NULL, NULL
	FROM messages m
	WHERE m.session_id = ?

	UNION ALL

	SELECT 'subagent_start' as event_type, s.started_at as event_ts, NULL, NULL, NULL, NULL,
	       s.id, s.session_id, NULL, s.type, s.prompt, NULL, s.status, s.ended_at, NULL
	FROM subagents s
	WHERE s.session_id = ?

	UNION ALL

	SELECT 'subagent_stop' as event_type, s.ended_at as event_ts, NULL, NULL, NULL, NULL,
	       s.id, s.session_id, NULL, s.type, s.result_summary, NULL, s.status, NULL, NULL
	FROM subagents s
	WHERE s.session_id = ? AND s.ended_at IS NOT NULL

	UNION ALL

	SELECT 'notification' as event_type, n.created_at as event_ts, NULL, NULL, NULL, NULL,
	       n.id, n.session_id, NULL, n.type, n.title, n.message, NULL, NULL, NULL
	FROM notifications n
	WHERE n.session_id = ?

	ORDER BY event_ts ASC
	LIMIT ? OFFSET ?
	`

	rows, err := db.Query(query,
		sessionID, sessionID, sessionID, sessionID, sessionID,
		limit, offset,
	)
	if err != nil {
		fmt.Printf("timeline query error: %v\n", err)
		return nil
	}
	defer rows.Close()

	var events []model.TimelineEvent
	for rows.Next() {
		var eventType, eventTs, id, sessionID, subagentID, field1, status, endedAt string
		var rawInput, rawOutput sql.NullString
		var durationMs sql.NullInt64

		err := rows.Scan(
			&eventType, &eventTs,
			&rawInput, &rawInput, &rawInput, &rawInput,
			&id, &sessionID, &subagentID, &field1, &rawInput, &rawOutput, &status, &endedAt, &durationMs,
		)
		if err != nil {
			continue
		}

		event := model.TimelineEvent{
			Type:      eventType,
			Timestamp: eventTs,
		}

		switch eventType {
		case "tool_call":
			tc := &model.ToolCall{
				ID:        id,
				SessionID: sessionID,
				Status:    status,
				ToolName:  field1,
				StartedAt: eventTs,
			}
			if subagentID != "" {
				tc.SubagentID = subagentID
			}
			if rawInput.Valid {
				tc.ToolInput = json.RawMessage(rawInput.String)
			}
			if rawOutput.Valid {
				tc.ToolOutput = json.RawMessage(rawOutput.String)
			}
			if endedAt != "" {
				tc.EndedAt = endedAt
			}
			if durationMs.Valid {
				tc.DurationMs = durationMs.Int64
			}
			event.ToolCall = tc

		case "message":
			msg := &model.Message{
				ID:        id,
				SessionID: sessionID,
				Role:      field1,
				Content:   rawInput.String,
				CreatedAt: eventTs,
			}
			if subagentID != "" {
				msg.SubagentID = subagentID
			}
			event.Message = msg

		case "subagent_start":
			sa := &model.Subagent{
				ID:        id,
				SessionID: sessionID,
				Type:      field1,
				Prompt:    rawInput.String,
				Status:    status,
				StartedAt: eventTs,
			}
			if endedAt != "" {
				sa.EndedAt = endedAt
			}
			event.Subagent = sa

		case "subagent_stop":
			sa := &model.Subagent{
				ID:            id,
				SessionID:     sessionID,
				Type:          field1,
				ResultSummary: rawInput.String,
				Status:        status,
				EndedAt:       eventTs,
			}
			event.Subagent = sa

		case "notification":
			notif := &model.Notification{
				ID:        id,
				SessionID: sessionID,
				Type:      field1,
				Title:     rawInput.String,
				Message:   rawOutput.String,
				CreatedAt: eventTs,
			}
			event.Notification = notif
		}

		events = append(events, event)
	}
	return events
}

// GetMessages returns all messages for a session.
func GetMessages(db *sql.DB, sessionID string) []model.Message {
	rows, err := db.Query(
		`SELECT id, session_id, subagent_id, role, content, created_at FROM messages WHERE session_id = ? ORDER BY created_at ASC`,
		sessionID,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var messages []model.Message
	for rows.Next() {
		var m model.Message
		var subagentID sql.NullString
		if err := rows.Scan(&m.ID, &m.SessionID, &subagentID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			continue
		}
		if subagentID.Valid {
			m.SubagentID = subagentID.String
		}
		messages = append(messages, m)
	}
	return messages
}

// GetTasks returns all tasks for a session.
func GetTasks(db *sql.DB, sessionID string) []model.Task {
	rows, err := db.Query(
		`SELECT id, session_id, subagent_id, subject, status, created_at, completed_at FROM tasks WHERE session_id = ? ORDER BY created_at DESC`,
		sessionID,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		var subagentID, completedAt sql.NullString
		if err := rows.Scan(&t.ID, &t.SessionID, &subagentID, &t.Subject, &t.Status, &t.CreatedAt, &completedAt); err != nil {
			continue
		}
		if subagentID.Valid {
			t.SubagentID = subagentID.String
		}
		if completedAt.Valid {
			t.CompletedAt = completedAt.String
		}
		tasks = append(tasks, t)
	}
	return tasks
}

// MarkIdleSessions updates sessions that have been idle beyond the threshold.
func MarkIdleSessions(db *sql.DB, idleSeconds int64) (int64, error) {
	result, err := db.Exec(
		`UPDATE sessions SET status = 'idle' WHERE status = 'running' AND last_activity_at < datetime('now', '-' || ? || ' seconds')`,
		idleSeconds,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// CleanupOldSessions deletes sessions that ended beyond the retention period.
func CleanupOldSessions(db *sql.DB, retentionHours int64) (int64, error) {
	result, err := db.Exec(
		`DELETE FROM sessions WHERE ended_at IS NOT NULL AND ended_at < datetime('now', '-' || ? || ' hours')`,
		retentionHours,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
