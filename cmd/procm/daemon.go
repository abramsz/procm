package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"procm/internal/daemon"
	"procm/internal/process"
)

func init() {
	register(&Command{
		Name:  "daemon",
		Usage: "start",
		Desc:  "Start the procm daemon service",
		Run:   runDaemon,
		Flags: func(fs *flag.FlagSet) {},
	})
}

func runDaemon(args []string) {
	// 检测 daemon 是否已在运行
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:9876/api/health")
	if err == nil {
		resp.Body.Close()
		fmt.Println("Daemon is already running at http://127.0.0.1:9876")
		return
	}

	// 初始化进程管理器
	store, err := process.NewAppStore()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to init store: %v\n", err)
		os.Exit(1)
	}

	mgr := process.NewManager(store)

	// 启动 HTTP server
	srv := daemon.NewServer(mgr)
	go func() {
		if err := srv.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		}
	}()

	// 等待关闭信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	// 清理：强制终止所有子进程
	for _, info := range mgr.GetAllInfo() {
		if info.Status == process.StatusRunning {
			mgr.ForceStop(info.Config.Name)
		}
	}
	srv.Shutdown()
}
