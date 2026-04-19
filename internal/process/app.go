package process

import (
	"os/exec"
	"time"
)

// AppConfig 应用配置，存储在 apps.json 中
type AppConfig struct {
	Name    string            `json:"name"`
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Dir     string            `json:"dir,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// ProcessStatus 进程运行状态
type ProcessStatus string

const (
	StatusStopped  ProcessStatus = "stopped"
	StatusRunning  ProcessStatus = "running"
	StatusExited   ProcessStatus = "exited"
	StatusStarting ProcessStatus = "starting"
)

// ProcessInfo 运行时进程信息（内存中维护，不持久化）
type ProcessInfo struct {
	Config    *AppConfig    `json:"config"`
	PID       int           `json:"pid"`
	Status    ProcessStatus `json:"status"`
	ExitCode  int           `json:"exit_code"`
	StartedAt *time.Time    `json:"started_at,omitempty"`
	StoppedAt *time.Time    `json:"stopped_at,omitempty"`
	Restarts  int           `json:"restarts"`
}

// RunningProcess daemon 内部使用，持有进程句柄
type RunningProcess struct {
	Info *ProcessInfo
	Cmd  *exec.Cmd
	Done chan struct{} // 进程退出时关闭
}
