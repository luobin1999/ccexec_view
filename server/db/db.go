package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() *sql.DB {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(fmt.Sprintf("failed to get home directory: %v", err))
	}

	dataDir := filepath.Join(homeDir, ".ccexec_view")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		panic(fmt.Sprintf("failed to create data directory: %v", err))
	}

	dbPath := filepath.Join(dataDir, "data.db")

	sqlDB, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=1")
	if err != nil {
		panic(fmt.Sprintf("failed to open database: %v", err))
	}

	if err := sqlDB.Ping(); err != nil {
		panic(fmt.Sprintf("failed to ping database: %v", err))
	}

	// Enable WAL mode explicitly (belt and suspenders)
	if _, err := sqlDB.Exec("PRAGMA journal_mode=WAL"); err != nil {
		panic(fmt.Sprintf("failed to set WAL mode: %v", err))
	}

	if _, err := sqlDB.Exec("PRAGMA foreign_keys=ON"); err != nil {
		panic(fmt.Sprintf("failed to enable foreign keys: %v", err))
	}

	createTables(sqlDB)
	createIndexes(sqlDB)

	return sqlDB
}

func createTables(db *sql.DB) {
	schema := `
	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		project_path TEXT NOT NULL DEFAULT '',
		started_at DATETIME NOT NULL DEFAULT (datetime('now')),
		ended_at DATETIME,
		last_activity_at DATETIME NOT NULL DEFAULT (datetime('now')),
		status TEXT NOT NULL DEFAULT 'running',
		model TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS subagents (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		type TEXT NOT NULL DEFAULT '',
		prompt TEXT NOT NULL DEFAULT '',
		started_at DATETIME NOT NULL DEFAULT (datetime('now')),
		ended_at DATETIME,
		status TEXT NOT NULL DEFAULT 'running',
		result_summary TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS tool_calls (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		subagent_id TEXT NOT NULL DEFAULT '',
		tool_name TEXT NOT NULL DEFAULT '',
		tool_input TEXT,
		tool_output TEXT,
		status TEXT NOT NULL DEFAULT 'pending',
		started_at DATETIME NOT NULL DEFAULT (datetime('now')),
		ended_at DATETIME,
		duration_ms INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		subagent_id TEXT NOT NULL DEFAULT '',
		role TEXT NOT NULL DEFAULT '',
		content TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS notifications (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		type TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL DEFAULT '',
		message TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS tasks (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		subagent_id TEXT NOT NULL DEFAULT '',
		subject TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME NOT NULL DEFAULT (datetime('now')),
		completed_at DATETIME,
		FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
	);
	`

	if _, err := db.Exec(schema); err != nil {
		panic(fmt.Sprintf("failed to create tables: %v", err))
	}
}

func createIndexes(db *sql.DB) {
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_tool_calls_session_id ON tool_calls(session_id)",
		"CREATE INDEX IF NOT EXISTS idx_tool_calls_session_id_tool_name ON tool_calls(session_id, tool_name)",
		"CREATE INDEX IF NOT EXISTS idx_tool_calls_subagent_id ON tool_calls(subagent_id)",
		"CREATE INDEX IF NOT EXISTS idx_subagents_session_id ON subagents(session_id)",
		"CREATE INDEX IF NOT EXISTS idx_messages_session_id ON messages(session_id)",
		"CREATE INDEX IF NOT EXISTS idx_notifications_session_id ON notifications(session_id)",
		"CREATE INDEX IF NOT EXISTS idx_tasks_session_id ON tasks(session_id)",
		"CREATE INDEX IF NOT EXISTS idx_sessions_status ON sessions(status)",
		"CREATE INDEX IF NOT EXISTS idx_sessions_last_activity ON sessions(last_activity_at)",
		"CREATE INDEX IF NOT EXISTS idx_tool_calls_status ON tool_calls(status)",
	}

	for _, idx := range indexes {
		if _, err := db.Exec(idx); err != nil {
			panic(fmt.Sprintf("failed to create index: %v", err))
		}
	}
}
