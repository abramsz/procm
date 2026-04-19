package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"procm/internal/tray"
)

func main() {
	// 检测 daemon 是否已在运行
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:9876/api/health")
	if err == nil {
		resp.Body.Close()
		// daemon 已运行，打开浏览器然后只运行 tray
		fmt.Println("Daemon is already running, starting tray...")
		runTray(nil, "")
		return
	}

	// 启动 daemon
	procmPath := findProcmExecutable()
	if procmPath == "" {
		fmt.Fprintf(os.Stderr, "procm executable not found in same directory\n")
		os.Exit(1)
	}

	fmt.Println("Starting daemon...")
	daemonCmd := exec.Command(procmPath, "daemon")
	// GUI 模式下不重定向 stdout/stderr，避免弹出控制台
	daemonCmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := daemonCmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start daemon: %v\n", err)
		os.Exit(1)
	}

	// 等待 daemon 启动
	time.Sleep(500 * time.Millisecond)

	// 检查 daemon 是否启动成功
	resp, err = client.Get("http://127.0.0.1:9876/api/health")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Daemon failed to start\n")
		os.Exit(1)
	}
	resp.Body.Close()

	// 只运行 tray
	runTray(daemonCmd, procmPath)
}

// findProcmExecutable 查找同目录下的 procm.exe
func findProcmExecutable() string {
	// 获取当前 exe 路径
	exePath, err := os.Executable()
	if err != nil {
		return ""
	}

	// 获取目录
	dir := filepath.Dir(exePath)

	// 构造 procm.exe 路径
	procmPath := filepath.Join(dir, "procm.exe")

	// 检查是否存在
	if _, err := os.Stat(procmPath); err == nil {
		return procmPath
	}

	return ""
}

// runTray 运行系统托盘
func runTray(daemonCmd *exec.Cmd, procmPath string) {
	// 监听 SIGINT/SIGTERM 信号，关闭时终止 daemon
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// 启动系统托盘（阻塞主线程）
	tray.Run(tray.Callbacks{
		OnStart: func() {
			// 重新启动 daemon
			if daemonCmd != nil && daemonCmd.Process != nil {
				daemonCmd = startDaemon(procmPath)
			}
		},
		OnShutdown: func() {
			// daemon 已关闭，确保进程被终止
			if daemonCmd != nil && daemonCmd.Process != nil {
				daemonCmd.Process.Kill()
			}
		},
		OnExit: func() {
			// 优雅关闭 daemon（会停止所有运行的应用）
			shutdownDaemonGracefully()
			// 如果 daemon 是由 GUI 启动的，确保进程被终止
			if daemonCmd != nil && daemonCmd.Process != nil {
				daemonCmd.Process.Kill()
			}
		},
	})

	// tray 退出时终止 daemon
	if daemonCmd != nil && daemonCmd.Process != nil {
		daemonCmd.Process.Kill()
	}
}

// startDaemon 启动 daemon
func startDaemon(procmPath string) *exec.Cmd {
	cmd := exec.Command(procmPath, "daemon")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start daemon: %v\n", err)
		return nil
	}
	fmt.Println("Daemon started")
	// 等待 daemon 启动
	time.Sleep(500 * time.Millisecond)
	return cmd
}

// shutdownDaemonGracefully 优雅关闭 daemon
func shutdownDaemonGracefully() {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post("http://127.0.0.1:9876/api/daemon/shutdown", "application/json", nil)
	if err != nil {
		// daemon 可能已经停止，忽略错误
		return
	}
	defer resp.Body.Close()
}
