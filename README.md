# procm

轻量级进程管理工具，类似 PM2，用于管理应用的启停、状态监控和日志查看。支持 Windows、Linux 和 macOS。

## 架构说明

procm 采用 **Daemon + CLI + 系统托盘** 三层架构：

| 组件 | 说明 |
|------|------|
| `procm.exe` | 纯 CLI 工具（控制台子系统），通过 HTTP API 与 daemon 通信 |
| `procm-gui.exe` | GUI 版本（Windows 子系统），双击启动系统托盘并自动拉起 daemon |
| Daemon | 后台守护进程，通过 HTTP API（`127.0.0.1:9876`）提供服务 |

**架构特点：**
- `procm.exe` 不包含任何 GUI 代码，适合终端使用和跨平台一致性
- `procm-gui.exe` 独占系统托盘功能，双击即启动，全程无控制台窗口
- Daemon 负责进程生命周期管理，CLI 和 GUI 均通过 API 与其交互

## 快速开始

### 1. 编译

```bash
go run tools/build.go
```

或使用完整构建流程：

```bash
go run tools/build.go all
```

### 2. 启动 Daemon

**方式一：GUI 模式（推荐 Windows 用户）**

双击 `procm-gui.exe`，系统托盘图标将出现，daemon 自动在后台启动。

**方式二：终端模式**

```bash
procm daemon
```

### 3. 注册应用

```bash
procm create --name myapp --command /path/to/myapp --args "-port,8080" --dir /work/dir --env "KEY=VALUE"
```

### 4. 启动/停止/查看

```bash
procm ps              # 查看所有应用状态
procm start myapp     # 启动应用
procm stop myapp      # 停止应用
procm logs myapp -f   # 实时查看日志
```

## CLI 命令参考

### `procm ps`

查看所有已注册应用的运行状态。

```bash
procm ps
```

输出示例：
```
NAME     PID     STATUS    UPTIME
----     ---     ------    ------
myapp    12345   running   2h30m
worker   -       stopped   -
```

### `procm create`

注册一个新应用到 procm（不会自动启动）。

```bash
procm create --name <name> --command <path> [flags]
```

**参数：**

| 参数 | 简写 | 说明 | 必填 |
|------|------|------|------|
| `--name` | | 应用名称 | 是 |
| `--command` | | 启动命令路径 | 是 |
| `--args` | | 命令参数（逗号分隔） | 否 |
| `--dir` | | 工作目录 | 否 |
| `--env` | | 环境变量（格式：`KEY=VALUE`，可多次指定） | 否 |

**示例：**

```bash
procm create --name web --command ./server --args "-port,8080" --env "DEBUG=1"
```

### `procm start <app>`

启动指定的已注册应用。

```bash
procm start myapp
```

### `procm stop <app>`

停止指定的正在运行的应用。

```bash
procm stop myapp
```

### `procm inspect <app>`

查看指定应用的详细信息，包括配置和运行时状态（JSON 格式）。

```bash
procm inspect myapp
```

### `procm logs <app>`

查看指定应用的日志输出。

```bash
procm logs myapp      # 显示最后 50 行
procm logs myapp -n 100    # 显示最后 100 行
procm logs myapp -f        # 持续跟踪日志输出
```

**参数：**

| 参数 | 简写 | 说明 | 默认值 |
|------|------|------|--------|
| `--follow` | `-f` | 持续跟踪日志输出 | `false` |
| `--lines` | `-n` | 显示最后 N 行 | `50` |

### `procm daemon`

启动 procm 后台守护进程，提供 HTTP API 服务（终端模式，无系统托盘）。

```bash
procm daemon
```

## 构建工具

`tools/build.go` 提供以下构建命令：

```bash
go run tools/build.go [command]
```

| 命令 | 说明 |
|------|------|
| `build` | 生成资源并编译 `procm.exe` + `procm-gui.exe`（默认） |
| `clean` | 清理编译产物（.exe、.syso 等） |
| `icon` | 从 PNG 生成 ICO 图标 |
| `winres` | 生成 Windows 资源文件（.syso） |
| `apps` | 编译 `apps/mockserver/mockserver.exe` |
| `all` | 完整构建流程：icon → winres → build |

## 项目结构

```
procm/
├── cmd/
│   ├── gui/           # procm-gui.exe 入口（Windows GUI 子系统）
│   ├── create.go      # create 命令
│   ├── daemon.go      # daemon 命令
│   ├── inspect.go     # inspect 命令
│   ├── logs.go        # logs 命令
│   ├── ps.go          # ps 命令
│   ├── root.go        # CLI 根命令
│   ├── start.go       # start 命令
│   └── stop.go        # stop 命令
├── internal/
│   ├── client/        # HTTP API 客户端
│   ├── daemon/        # HTTP server 和 handler
│   ├── logger/        # 日志管理
│   ├── process/       # 进程管理核心逻辑
│   └── tray/          # 系统托盘实现
├── tools/
│   ├── build.go       # 构建脚本
│   └── png2ico.go     # 图标转换工具
├── apps/
│   └── mockserver/    # 测试用的 mock HTTP server
├── docs/              # 图标资源
├── main.go            # procm.exe 入口
└── go.mod             # Go 模块定义
```

## 跨平台支持

procm 支持 Windows、Linux 和 macOS：

- **Windows**：完整支持，包括系统托盘和 Windows 资源图标
- **Linux**：CLI 功能完整，daemon 模式可用
- **macOS**：CLI 功能完整，daemon 模式可用

平台差异通过 Go 的 build tags 隔离：
- `internal/process/proc_windows.go` — Windows 进程操作
- `internal/process/proc_unix.go` — Unix/Linux/macOS 进程操作

## 数据存储

| 路径 | 说明 |
|------|------|
| `~/.procm/state.json` | 应用配置和状态存储 |
| `~/.procm/logs/<app>.log` | 应用日志输出 |

## 开发依赖

- Go 1.21+
- [go-winres](https://github.com/tc-hib/go-winres)（可选，用于生成 Windows 资源）

安装 go-winres：

```bash
go install github.com/tc-hib/go-winres@latest
```
