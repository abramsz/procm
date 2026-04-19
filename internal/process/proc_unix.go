//go:build !windows

package process

import (
	"fmt"
	"os/exec"
	"syscall"
)

func setupSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

func terminateProcess(pid int) error {
	// 先发 SIGTERM
	if err := syscall.Kill(-pid, syscall.SIGTERM); err != nil {
		// 如果 SIGTERM 失败，尝试 SIGKILL
		if err2 := syscall.Kill(-pid, syscall.SIGKILL); err2 != nil {
			return fmt.Errorf("终止进程失败: %w", err2)
		}
	}
	return nil
}

// assignProcessToJob Unix 上无需操作（Job Object 是 Windows 特有）
func assignProcessToJob(cmd *exec.Cmd) {
	// Unix 系统上无需特殊处理
}
