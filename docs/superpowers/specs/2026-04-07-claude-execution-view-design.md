# Claude Execution View - Design Spec

## Overview

A local web application for monitoring running Claude Code sessions. Users can see all active sessions, drill down into any session to inspect subagent execution, tool calls, plan/task progress, and conversation flow in real time.

## Architecture

```
Claude Code ──(http hooks)──→ Go Backend (:9090)
                                  │
                                  ├── SQLite (~/.ccexec_view/data.db)
                                  ├── REST API (/api/*)
                                  └── Static files (React build)
                                         │
                                    React Frontend
                                    (polls every 3s)
```

**Data collection**: Claude Code hooks (type `http`) POST event JSON directly to Go Backend. No shell scripts, no MCP server needed for data flow.

**Storage**: SQLite in `~/.ccexec_view/data.db`. Single file, no external dependencies.

**Serving**: Go binary embeds React static build and serves everything on one port.

**MCP Server** (v2, optional): A separate MCP server that provides Claude Code with tools to query its own execution stats. Not required for v1.

## Hook Configuration

The user adds the following to `~/.claude/settings.json` (or project-level `.claude/settings.json`):

```json
{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/session-start",
            "timeout": 5
          }
        ]
      }
    ],
    "SessionEnd": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/session-end",
            "timeout": 5
          }
        ]
      }
    ],
    "PreToolUse": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/pre-tool-use",
            "timeout": 5
          }
        ]
      }
    ],
    "PostToolUse": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/post-tool-use",
            "timeout": 5
          }
        ]
      }
    ],
    "PostToolUseFailure": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/post-tool-use-failure",
            "timeout": 5
          }
        ]
      }
    ],
    "SubagentStart": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/subagent-start",
            "timeout": 5
          }
        ]
      }
    ],
    "SubagentStop": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/subagent-stop",
            "timeout": 5
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/stop",
            "timeout": 5
          }
        ]
      }
    ],
    "StopFailure": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/stop-failure",
            "timeout": 5
          }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/user-prompt",
            "timeout": 5
          }
        ]
      }
    ],
    "Notification": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/notification",
            "timeout": 5
          }
        ]
      }
    ],
    "TaskCreated": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/task-created",
            "timeout": 5
          }
        ]
      }
    ],
    "TaskCompleted": [
      {
        "hooks": [
          {
            "type": "http",
            "url": "http://localhost:9090/api/hooks/task-completed",
            "timeout": 5
          }
        ]
      }
    ]
  }
}
```

All hooks use `async: true` by default (non-blocking for Claude Code). The hook setup script (`ccexec-setup`) automates this configuration.

## Data Model

### sessions
| Column | Type | Description |
|--------|------|-------------|
| id | TEXT PK | session_id from hook |
| project_path | TEXT | cwd from hook events |
| started_at | DATETIME | SessionStart timestamp |
| ended_at | DATETIME | SessionEnd timestamp (nullable) |
| last_activity_at | DATETIME | Updated on each event |
| status | TEXT | running / idle / completed / error |
| model | TEXT | Claude model being used (if available) |

### subagents
| Column | Type | Description |
|--------|------|-------------|
| id | TEXT PK | agent_id from hook |
| session_id | TEXT FK | Parent session |
| type | TEXT | agent_type (Explore, Plan, general-purpose, etc.) |
| prompt | TEXT | The prompt/task given to the subagent |
| started_at | DATETIME | SubagentStart timestamp |
| ended_at | DATETIME | SubagentStop timestamp (nullable) |
| status | TEXT | running / completed / error |
| result_summary | TEXT | last_assistant_message from SubagentStop |

### tool_calls
| Column | Type | Description |
|--------|------|-------------|
| id | TEXT PK | UUID generated by Go backend |
| session_id | TEXT FK | Parent session |
| subagent_id | TEXT FK | Parent subagent (nullable) |
| tool_name | TEXT | Bash, Read, Write, Edit, Agent, etc. |
| tool_input | TEXT | JSON string of tool input |
| tool_output | TEXT | JSON string of tool output (nullable, from PostToolUse) |
| status | TEXT | success / error |
| started_at | DATETIME | PreToolUse timestamp |
| ended_at | DATETIME | PostToolUse timestamp (nullable) |
| duration_ms | INTEGER | Calculated from start/end |

### messages
| Column | Type | Description |
|--------|------|-------------|
| id | TEXT PK | UUID |
| session_id | TEXT FK | Parent session |
| subagent_id | TEXT FK | Parent subagent (nullable) |
| role | TEXT | user / assistant |
| content | TEXT | Message content |
| created_at | DATETIME | Timestamp |

### notifications
| Column | Type | Description |
|--------|------|-------------|
| id | TEXT PK | UUID |
| session_id | TEXT FK | Parent session |
| type | TEXT | permission_prompt / idle_prompt / auth_success |
| title | TEXT | Notification title |
| message | TEXT | Notification message |
| created_at | DATETIME | Timestamp |

### tasks
| Column | Type | Description |
|--------|------|-------------|
| id | TEXT PK | Task ID from hook (if available) |
| session_id | TEXT FK | Parent session |
| subagent_id | TEXT FK | Parent subagent (nullable) |
| subject | TEXT | Task subject |
| status | TEXT | created / in_progress / completed |
| created_at | DATETIME | Timestamp |
| completed_at | DATETIME | Timestamp (nullable) |

## API Design

### Hook Endpoints (receives events from Claude Code)

All hook endpoints accept POST with JSON body matching Claude Code hook format. They return `200 OK` with `{ "continue": true }` immediately.

| Endpoint | Hook Event |
|----------|-----------|
| POST /api/hooks/session-start | SessionStart |
| POST /api/hooks/session-end | SessionEnd |
| POST /api/hooks/pre-tool-use | PreToolUse |
| POST /api/hooks/post-tool-use | PostToolUse |
| POST /api/hooks/post-tool-use-failure | PostToolUseFailure |
| POST /api/hooks/subagent-start | SubagentStart |
| POST /api/hooks/subagent-stop | SubagentStop |
| POST /api/hooks/stop | Stop |
| POST /api/hooks/stop-failure | StopFailure |
| POST /api/hooks/user-prompt | UserPromptSubmit |
| POST /api/hooks/notification | Notification |
| POST /api/hooks/task-created | TaskCreated |
| POST /api/hooks/task-completed | TaskCompleted |

### Query Endpoints (consumed by React frontend)

| Endpoint | Method | Description |
|----------|--------|-------------|
| /api/sessions | GET | List all sessions. Query params: `status=running`, `limit=50` |
| /api/sessions/:id | GET | Full session detail (session + subagents + recent tool calls + messages + tasks) |
| /api/sessions/:id/tool-calls | GET | Tool calls for session. Query params: `subagent_id`, `tool_name`, `limit`, `offset` |
| /api/sessions/:id/subagents | GET | Subagents for session with their stats |
| /api/sessions/:id/timeline | GET | Chronological event timeline. Query params: `limit`, `offset`, `since` |
| /api/sessions/:id/messages | GET | Conversation messages |
| /api/sessions/:id/tasks | GET | Task list with status |
| /api/health | GET | Health check |

### Setup Endpoint

| Endpoint | Method | Description |
|----------|--------|-------------|
| /api/setup | POST | Generate and return the hooks config JSON to be added to settings.json |

## UI Design

### Sessions List Page (/)

```
┌──────────────────────────────────────────────────────┐
│  Claude Execution View          [Auto-refresh: 3s]  │
├──────────────────────────────────────────────────────┤
│                                                       │
│  ┌────────────────────────────────────────────────┐  │
│  │ ● Running    ~/projects/myapp                  │  │
│  │   Started 2m ago  │  47 tool calls  │  3 agents │  │
│  │   ████████░░░░░░░░░░░░░░░░░░░░░░░  Tasks: 4/7  │  │
│  └────────────────────────────────────────────────┘  │
│                                                       │
│  ┌────────────────────────────────────────────────┐  │
│  │ ○ Idle       ~/projects/other-app              │  │
│  │   Started 15m ago  │  128 tool calls  │  0 agts │  │
│  └────────────────────────────────────────────────┘  │
│                                                       │
│  ┌────────────────────────────────────────────────┐  │
│  │ ✓ Completed  ~/projects/finished-app           │  │
│  │   30m ago  │  256 tool calls  │  5 agents      │  │
│  └────────────────────────────────────────────────┘  │
│                                                       │
└──────────────────────────────────────────────────────┘
```

Each session card shows:
- Status indicator (colored dot: green=running, yellow=idle, gray=completed, red=error)
- Project path
- Duration, tool call count, active subagent count
- Task progress bar (if tasks exist)

### Session Detail Page (/session/:id)

```
┌──────────────────────────────────────────────────────┐
│  ← Sessions  │  ~/projects/myapp                     │
│  ● Running  │  Started 2m ago  │  Claude Opus 4.6   │
├──────────────────────────────────────────────────────┤
│  [Timeline] [Subagents(3)] [Tool Calls] [Tasks(4/7)] │
├──────────────────────────────────────────────────────┤
│                                                       │
│  === Timeline (default tab) ===                       │
│                                                       │
│  14:32:01  💬 User                                    │
│            "Refactor the auth module"                 │
│                                                       │
│  14:32:02  🔧 Bash  ✓ 245ms                          │
│            $ ls src/auth/                             │
│                                                       │
│  14:32:04  🔧 Read  ✓ 12ms                           │
│            src/auth/handler.ts                        │
│                                                       │
│  14:32:05  🤖 Agent (Explore) started                 │
│  ┌─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┐  │
│  │  14:32:06  🔧 Grep  ✓ 45ms                      │  │
│  │            pattern: "middleware"                   │  │
│  │  14:32:07  🔧 Read  ✓ 8ms                       │  │
│  │            src/auth/middleware.ts                  │  │
│  │  14:32:10  ✅ Agent completed (4.2s)             │  │
│  └─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘  │
│                                                       │
│  14:32:11  🔧 Write  ✓ 3ms                           │
│            src/auth/handler.ts                        │
│                                                       │
└──────────────────────────────────────────────────────┘
```

**Tab details:**

- **Timeline**: Chronological event stream. Subagent events are nested (indented). Each entry shows timestamp, icon, tool name, status, duration. Expandable to see input/output details.
- **Subagents**: List of subagents with type, status, duration, tool call count, result summary. Click to filter timeline by that subagent.
- **Tool Calls**: Filterable table (by tool name, status, subagent). Columns: time, tool, status, duration, subagent. Click to expand full input/output.
- **Tasks**: Task list with status (created/in_progress/completed). Progress visualization.

### Tool Call Detail (expandable panel)

```
┌──────────────────────────────────────────────┐
│  🔧 Bash  ✓  245ms  │  14:32:02            │
├──────────────────────────────────────────────┤
│  Input:                                      │
│  ┌──────────────────────────────────────┐    │
│  │ { "command": "ls src/auth/" }       │    │
│  └──────────────────────────────────────┘    │
│                                               │
│  Output:                                     │
│  ┌──────────────────────────────────────┐    │
│  │ handler.ts  middleware.ts  utils.ts   │    │
│  └──────────────────────────────────────┘    │
└──────────────────────────────────────────────┘
```

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Backend | Go 1.22+, net/http, chi router |
| Database | SQLite (modernc.org/sqlite - pure Go, no CGO) |
| Frontend | React 18 + TypeScript |
| Build | Vite |
| Styling | Tailwind CSS |
| Routing | React Router v6 |
| Data fetching | fetch API + custom hooks (no heavy library) |

## Project Structure

```
ccexec_view/
├── server/                  # Go backend
│   ├── main.go              # Entry point, starts HTTP server
│   ├── db/
│   │   ├── db.go            # SQLite connection + migrations
│   │   └── queries.go       # Database query functions
│   ├── handler/
│   │   ├── hooks.go         # Hook event receivers (POST)
│   │   └── api.go           # Query endpoints (GET)
│   ├── model/
│   │   └── models.go        # Data structures
│   └── go.mod
├── web/                     # React frontend
│   ├── src/
│   │   ├── main.tsx
│   │   ├── App.tsx
│   │   ├── pages/
│   │   │   ├── SessionsPage.tsx
│   │   │   └── SessionDetailPage.tsx
│   │   ├── components/
│   │   │   ├── SessionCard.tsx
│   │   │   ├── Timeline.tsx
│   │   │   ├── ToolCallItem.tsx
│   │   │   ├── SubagentPanel.tsx
│   │   │   ├── ToolCallsTable.tsx
│   │   │   ├── TaskList.tsx
│   │   │   └── JsonViewer.tsx
│   │   ├── hooks/
│   │   │   ├── useSessions.ts
│   │   │   ├── useSessionDetail.ts
│   │   │   └── usePolling.ts
│   │   └── api/
│   │       └── client.ts
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   └── tailwind.config.js
├── setup/
│   └── ccexec-setup.go      # CLI tool to configure hooks
├── docs/
│   └── superpowers/specs/
└── Makefile                 # Build + run commands
```

## Build & Run

```bash
# Build Go backend (embeds React build)
make build

# Run
./ccexec_view

# Or develop mode (Go + Vite dev server)
make dev
```

The Go binary embeds the React production build at compile time. In dev mode, the Go server proxies `/api` to itself and `/` to the Vite dev server.

## Session Idle Detection

A session is considered "idle" if no events have been received in the last 60 seconds. The Go backend runs a background goroutine that periodically checks `last_activity_at` and updates session status accordingly.

## Data Retention

Sessions older than 24 hours are automatically cleaned up on startup. This can be configured via environment variable `CCEXEC_RETENTION_HOURS`.

## Setup Script

A `ccexec-setup` command (or a simple shell script) reads the current `~/.claude/settings.json`, merges in the hook configuration, and writes it back. It can also remove the hooks on `ccexec-setup --uninstall`.
