# Claude Execution View

A local web application for monitoring running Claude Code sessions. View all active sessions, drill down to inspect subagent execution, tool calls, plan/task progress, and conversation flow in real time.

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

## Quick Start

### Build

```bash
make build
```

### Run

```bash
./ccexec_view
```

Open http://localhost:9090 in your browser.

### Development Mode

```bash
# Terminal 1: Start Go backend (proxies to Vite)
CCEXEC_DEV=true ./ccexec_view

# Terminal 2: Start Vite dev server
cd web && npm run dev
```

## Configure Claude Code Hooks

Visit http://localhost:9090/setup to get the hooks configuration JSON.

Add it to your `~/.claude/settings.json` under the `hooks` key:

```json
{
  "hooks": {
    "SessionStart": [{ "hooks": [{ "type": "http", "url": "http://localhost:9090/hook/session-start", "timeout": 5 }] }],
    ...
  }
}
```

Or fetch the full config via API:

```bash
curl -s http://localhost:9090/api/setup | python3 -m json.tool
```

## Features

- **Sessions List** — View all active/recent Claude Code sessions with status, tool call count, subagent count, and task progress
- **Session Detail** — Drill down into any session
- **Timeline** — Chronological event stream with nested subagent blocks
- **Subagents** — Track subagent (Explore, Plan, etc.) lifecycle and results
- **Tool Calls** — Filterable table of all tool invocations with expandable input/output
- **Tasks** — Monitor task creation and completion progress

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Backend | Go + chi + SQLite |
| Frontend | React 19 + TypeScript + Vite + Tailwind CSS |
| Data Collection | Claude Code hooks (http type) |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `CCEXEC_PORT` | `9090` | Server port |
| `CCEXEC_DEV` | `false` | Enable dev mode (proxy to Vite) |
| `CCEXEC_RETENTION_HOURS` | `24` | Session data retention period |

## Project Structure

```
ccexec_view/
├── server/           # Go backend
│   ├── main.go
│   ├── db/           # SQLite init + queries
│   ├── handler/      # HTTP handlers (hooks + API)
│   └── model/        # Data structures
├── web/              # React frontend
│   └── src/
│       ├── pages/    # SessionsPage, SessionDetailPage, SetupPage
│       ├── components/ # SessionCard, Timeline, ToolCallsTable, etc.
│       ├── hooks/    # usePolling, useSessions, useSessionDetail
│       └── api/      # API client
└── Makefile
```

## License

MIT
