//go:build ignore

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	fmt.Println("[dev] starting procm daemon in watch mode...")

	// 启动 daemon
	daemonCmd := startDaemon()

	// 等待 daemon 真正启动
	for {
		time.Sleep(500 * time.Millisecond)
		if daemonCmd.Process == nil {
			continue
		}
		// 检查 daemon 是否启动成功
		cmd := exec.Command("powershell", "-Command", "(Invoke-WebRequest -Uri 'http://127.0.0.1:9876/api/health' -UseBasicParsing -TimeoutSec 1).StatusCode")
		out, _ := cmd.Output()
		if strings.Contains(string(out), "200") {
			break
		}
	}

	fmt.Println("[dev] watching for changes...")

	// 文件修改时间缓存
	lastMod := make(map[string]time.Time)

	// 每秒扫描一次
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		changed := false
		// 只监控 cmd 和 internal 目录
		for _, dir := range []string{"cmd", "internal"} {
			filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				if !strings.HasSuffix(p, ".go") {
					return nil
				}
				if modTime := info.ModTime(); modTime.After(lastMod[p]) {
					lastMod[p] = modTime
					changed = true
				}
				return nil
			})
		}

		if changed {
			fmt.Println("\n[dev] detected change, restarting daemon...")

			// 终止当前 daemon
			if daemonCmd.Process != nil {
				daemonCmd.Process.Kill()
				daemonCmd.Wait()
			}

			// 重新启动
			daemonCmd = startDaemon()
			fmt.Println("[dev] watching for changes...")
		}
	}
}

func startDaemon() *exec.Cmd {
	cmd := exec.Command("go", "run", "./cmd/procm", "daemon")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Start()
	return cmd
}
