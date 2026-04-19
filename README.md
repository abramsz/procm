# ProcM

A lightweight cross-platform process management tool, similar to PM2, for managing application lifecycle, status monitoring, and log viewing. Supports Windows, Linux, and macOS.

## Architecture

ProcM uses a **Daemon + CLI + GUI** three-layer architecture:

| Component | Description |
|-----------|-------------|
| `procm.exe` | Pure CLI tool (console subsystem), communicates with daemon via HTTP API |
| `procm-gui.exe` | GUI version (Windows subsystem), launches system tray and auto-starts daemon |
| Daemon | Background service, provides HTTP API at `127.0.0.1:9876` |

**Architecture Features:**
- `procm.exe` contains no GUI code, suitable for terminal use and cross-platform consistency
- `procm-gui.exe` exclusively handles system tray functionality, double-click to start, no console window
- Daemon manages process lifecycle, both CLI and GUI communicate with it via API

## Features

### System Tray (procm-gui.exe)

Right-click tray icon to access:

| Menu Item | Description |
|-----------|-------------|
| Open in Browser | Launch web dashboard |
| Start Daemon | Start daemon process (enabled when daemon is stopped) |
| Restart Daemon | Restart daemon and all running applications (enabled when daemon is running) |
| Shutdown Daemon | Shutdown daemon and stop all applications (enabled when daemon is running) |
| Open Logs Dir | Open log directory in file explorer |
| Exit | Exit tray, gracefully shutdown daemon and all applications |

### Web Dashboard

Access at `http://127.0.0.1:9876`

Features:
- View all registered applications with status (running/stopped/exited)
- Start/Stop/Restart applications
- View application logs in real-time
- Create new applications
- Edit application configuration
- Light/Dark theme toggle

### CLI Commands

```bash
procm ps              # View all application statuses
procm start myapp     # Start application
procm stop myapp      # Stop application
procm logs myapp -f   # Follow application logs
procm create ...      # Register new application
procm inspect myapp   # View application details
procm daemon          # Start daemon (terminal mode)
```

## Quick Start

### 1. Build

```bash
go run tools/build.go
```

Or use the full build pipeline:

```bash
go run tools/build.go all
```

### 2. Start Daemon

**Option 1: GUI Mode (Recommended for Windows)**

Double-click `procm-gui.exe`. The system tray icon will appear, and daemon starts automatically in the background.

**Option 2: Terminal Mode**

```bash
procm daemon
```

### 3. Register Application

```bash
procm create --name myapp --command /path/to/myapp --args "-port,8080" --dir /work/dir --env "KEY=VALUE"
```

### 4. Start/Stop/View

```bash
procm ps              # View all application statuses
procm start myapp     # Start application
procm stop myapp      # Stop application
procm logs myapp -f   # Follow logs in real-time
```

## CLI Command Reference

### `procm ps`

View running status of all registered applications.

```bash
procm ps
```

### `procm create`

Register a new application with procm (does not auto-start).

```bash
procm create --name <name> --command <path> [flags]
```

**Parameters:**

| Parameter | Short | Description | Required |
|-----------|-------|-------------|----------|
| `--name` | | Application name | Yes |
| `--command` | | Command path | Yes |
| `--args` | | Command arguments (comma-separated) | No |
| `--dir` | | Working directory | No |
| `--env` | | Environment variables (format: `KEY=VALUE`, can be specified multiple times) | No |

### `procm start <app>`

Start a registered application.

```bash
procm start myapp
```

### `procm stop <app>`

Stop a running application.

```bash
procm stop myapp
```

### `procm inspect <app>`

View detailed information about an application, including configuration and runtime status (JSON format).

```bash
procm inspect myapp
```

### `procm logs <app>`

View application log output.

```bash
procm logs myapp      # Show last 50 lines
procm logs myapp -n 100    # Show last 100 lines
procm logs myapp -f        # Continuously follow log output
```

### `procm daemon`

Start procm background daemon, providing HTTP API service (terminal mode, no system tray).

```bash
procm daemon
```

## Build Tools

`tools/build.go` provides the following build commands:

```bash
go run tools/build.go [command]
```

| Command | Description |
|---------|-------------|
| `build` | Build `procm.exe` + `procm-gui.exe` |
| `procm` | Build `procm.exe` only (CLI) |
| `procm-gui` | Build `procm-gui.exe` only (GUI with tray) |
| `mockserver` | Build `mockserver.exe` |
| `apps` | Build all apps (mockserver) |
| `web` | Build web dashboard (yarn install && yarn build) |
| `icon` | Generate ICO from PNG |
| `winres` | Generate Windows resource files (.syso) |
| `clean` | Clean build artifacts |
| `all` | Full build: web → icon → winres → build |

## Project Structure

```
procm/
├── cmd/
│   ├── procm/           # procm.exe entry point
│   │   ├── main.go
│   │   ├── daemon.go    # daemon command
│   │   ├── start.go     # start command
│   │   ├── stop.go      # stop command
│   │   ├── ps.go        # ps command
│   │   ├── logs.go      # logs command
│   │   ├── create.go     # create command
│   │   ├── inspect.go   # inspect command
│   │   └── root.go      # CLI root
│   └── procm-gui/       # procm-gui.exe entry point (Windows GUI)
├── internal/
│   ├── client/          # HTTP API client
│   ├── daemon/          # HTTP server and handlers
│   ├── logger/          # Log management
│   ├── process/         # Process management core
│   │   ├── proc_windows.go   # Windows-specific implementation
│   │   └── proc_unix.go      # Unix/Linux/macOS implementation
│   └── tray/            # System tray implementation
│       ├── tray_windows.go   # Windows tray
│       ├── tray_unix.go      # Unix tray
│       └── types.go          # Callbacks and types
├── ui/                  # Web dashboard (React + Vite)
│   ├── src/
│   │   ├── components/  # React components
│   │   ├── lib/         # API and utilities
│   │   ├── App.tsx      # Main app component
│   │   └── index.css    # Tailwind styles
│   └── index.html       # Entry HTML
├── apps/
│   └── mockserver/      # Mock HTTP server for testing
├── tools/
│   ├── build.go         # Build script
│   ├── png2ico.go      # Icon conversion tool
│   └── dev.go          # Development script
├── docs/                # Icon resources
├── go.mod               # Go module definition
└── go.sum
```

## Cross-Platform Support

ProcM supports Windows, Linux, and macOS:

- **Windows**: Full support including system tray and Windows resource icons
- **Linux**: CLI functionality complete, daemon mode available
- **macOS**: CLI functionality complete, daemon mode available

Platform differences are isolated using Go build tags:
- `internal/process/proc_windows.go` — Windows process operations
- `internal/process/proc_unix.go` — Unix/Linux/macOS process operations

## Data Storage

| Path | Description |
|------|-------------|
| `~/.procm/state.json` | Application configuration and status storage |
| `~/.procm/logs/<app>.log` | Application log output |

## Development Dependencies

- Go 1.21+
- [go-winres](https://github.com/tc-hib/go-winres) (optional, for Windows resource generation)

Install go-winres:

```bash
go install github.com/tc-hib/go-winres@latest
```

## Process Lifecycle

### Graceful Shutdown

When tray exits or daemon is shutdown via API:

1. All running applications receive stop signal
2. Wait for all applications to stop (synchronous)
3. Flush application logs
4. Close daemon gracefully

### Windows Job Object

On Windows, processes started by daemon are assigned to a Job Object with `KILL_ON_JOB_CLOSE` flag. This ensures:

- When daemon is killed, all child processes are automatically terminated
- No orphaned processes remain

## Web Dashboard Features

- **Application List**: Sorted by name, showing status, PID, start time
- **Actions**: Start, Stop, View Logs, Edit, Delete
- **Real-time Logs**: Follow log output via SSE (Server-Sent Events)
- **Theme**: Light/Dark mode toggle with localStorage persistence
- **Create/Edit Modal**: Form-based application configuration

## License

MIT
