package model

import "encoding/json"

// Session represents a Claude Code execution session.
type Session struct {
	ID             string `json:"id"`
	ProjectPath    string `json:"project_path"`
	StartedAt      string `json:"started_at"`
	EndedAt        string `json:"ended_at"`
	LastActivityAt string `json:"last_activity_at"`
	Status         string `json:"status"`
	Model          string `json:"model"`
}

// Subagent represents a sub-agent spawned by the main agent.
type Subagent struct {
	ID            string `json:"id"`
	SessionID     string `json:"session_id"`
	Type          string `json:"type"`
	Prompt        string `json:"prompt"`
	StartedAt     string `json:"started_at"`
	EndedAt       string `json:"ended_at"`
	Status        string `json:"status"`
	ResultSummary string `json:"result_summary"`
	ToolCallCount int    `json:"tool_call_count"`
}

// ToolCall represents a single tool invocation.
type ToolCall struct {
	ID         string          `json:"id"`
	SessionID  string          `json:"session_id"`
	SubagentID string          `json:"subagent_id"`
	ToolName   string          `json:"tool_name"`
	ToolInput  json.RawMessage `json:"tool_input"`
	ToolOutput json.RawMessage `json:"tool_output"`
	Status     string          `json:"status"`
	StartedAt  string          `json:"started_at"`
	EndedAt    string          `json:"ended_at"`
	DurationMs int64           `json:"duration_ms"`
}

// Message represents a conversation message.
type Message struct {
	ID         string `json:"id"`
	SessionID  string `json:"session_id"`
	SubagentID string `json:"subagent_id"`
	Role       string `json:"role"`
	Content    string `json:"content"`
	CreatedAt  string `json:"created_at"`
}

// Notification represents a system notification.
type Notification struct {
	ID         string `json:"id"`
	SessionID  string `json:"session_id"`
	Type       string `json:"type"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	CreatedAt  string `json:"created_at"`
}

// Task represents a tracked task.
type Task struct {
	ID          string `json:"id"`
	SessionID   string `json:"session_id"`
	SubagentID  string `json:"subagent_id"`
	Subject     string `json:"subject"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	CompletedAt string `json:"completed_at"`
}

// SessionDetail aggregates a session with all its related data.
type SessionDetail struct {
	Session            Session     `json:"session"`
	Subagents          []Subagent  `json:"subagents"`
	Messages           []Message   `json:"messages"`
	Tasks              []Task      `json:"tasks"`
	ToolCallCount      int         `json:"tool_call_count"`
	ActiveSubagentCount int        `json:"active_subagent_count"`
}

// TimelineEvent represents a single event in the session timeline.
type TimelineEvent struct {
	Type        string        `json:"type"`
	ToolCall    *ToolCall     `json:"tool_call,omitempty"`
	Message     *Message      `json:"message,omitempty"`
	Subagent    *Subagent     `json:"subagent,omitempty"`
	Notification *Notification `json:"notification,omitempty"`
	Timestamp   string        `json:"timestamp"`
}

// HookEvent represents the incoming JSON payload from Claude Code hooks.
type HookEvent struct {
	SessionID        string          `json:"session_id"`
	TranscriptPath   string          `json:"transcript_path"`
	Cwd              string          `json:"cwd"`
	HookEventName    string          `json:"hook_event_name"`
	ToolName         string          `json:"tool_name"`
	ToolInput        json.RawMessage `json:"tool_input"`
	ToolOutput       json.RawMessage `json:"tool_output"`
	ToolUseID        string          `json:"tool_use_id"`
	AgentID          string          `json:"agent_id"`
	AgentType        string          `json:"agent_type"`
	Prompt           string          `json:"prompt"`
	Message          string          `json:"message"`
	Title            string          `json:"title"`
	NotificationType string          `json:"notification_type"`
	StopHookActive   bool            `json:"stop_hook_active"`
}
