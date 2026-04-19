//go:build windows

package process

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"procm/internal/logger"
)

type Manager struct {
	mu        sync.RWMutex
	Store     *AppStore
	processes map[string]*RunningProcess
}

func NewManager(store *AppStore) *Manager {
	m := &Manager{
		Store:     store,
		processes: make(map[string]*RunningProcess),
	}
	return m
}

func (m *Manager) Start(appName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查是否已在运行
	if rp, ok := m.processes[appName]; ok && rp.Info.Status == StatusRunning {
		return fmt.Errorf("应用 %q 已在运行 (PID: %d)", appName, rp.Info.PID)
	}

	// 获取应用配置
	app, err := m.Store.Get(appName)
	if err != nil {
		return err
	}

	// 获取日志文件
	logFile, err := logger.GetLogFile(appName)
	if err != nil {
		return fmt.Errorf("创建日志文件失败: %w", err)
	}

	// 构建命令
	var cmd *exec.Cmd
	if filepath.IsAbs(app.Command) {
		cmd = exec.Command(app.Command, app.Args...)
	} else if app.Dir != "" {
		// 禁止路径穿越
		if strings.Contains(app.Command, "..") {
			return fmt.Errorf("command 不允许包含 '..' 路径穿越")
		}
		cmd = exec.Command(filepath.Join(app.Dir, app.Command), app.Args...)
	} else {
		// 使用 command 所在目录作为 dir
		cmd = exec.Command(app.Command, app.Args...)
		cmd.Dir = filepath.Dir(app.Command)
	}

	if app.Dir != "" && filepath.IsAbs(app.Command) {
		cmd.Dir = app.Dir
	}

	// 设置环境变量
	if len(app.Env) > 0 {
		cmd.Env = appendEnv(app.Env)
	}

	cmd.Stdout = logFile
	cmd.Stderr = logFile

	// 平台特定：设置进程分离属性
	setupSysProcAttr(cmd)

	if err := cmd.Start(); err != nil {
		logFile.Close()
		return fmt.Errorf("启动应用 %q 失败: %w", appName, err)
	}

	// 平台特定：将进程分配到 Job Object，确保 kill daemon 时子进程也被终止
	assignProcessToJob(cmd)

	now := time.Now()
	info := &ProcessInfo{
		Config:    app,
		PID:       cmd.Process.Pid,
		Status:    StatusRunning,
		StartedAt: &now,
	}

	rp := &RunningProcess{
		Info: info,
		Cmd:  cmd,
		Done: make(chan struct{}),
	}

	m.processes[appName] = rp

	// 后台 goroutine 等待进程退出
	go func() {
		err := cmd.Wait()

		// 等待一小段时间让进程完成日志写入（优雅退出）
		time.Sleep(500 * time.Millisecond)

		// 刷新并关闭日志文件
		logFile.Sync()
		logFile.Close()

		// 写入退出日志
		logFile2, _ := logger.GetLogFile(appName)
		if logFile2 != nil {
			ts := time.Now().Format("2006-01-02 15:04:05")
			var exitMsg string
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					exitMsg = fmt.Sprintf("[%s] Process exited with code %d\n", ts, exitErr.ExitCode())
				} else {
					exitMsg = fmt.Sprintf("[%s] Process exited with error: %v\n", ts, err)
				}
			} else {
				exitMsg = fmt.Sprintf("[%s] Process exited normally\n", ts)
			}
			logFile2.WriteString(exitMsg)
			logFile2.Close()
		}

		m.mu.Lock()
		defer m.mu.Unlock()

		stopped := time.Now()
		info.StoppedAt = &stopped
		info.Status = StatusExited
		info.PID = 0

		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				info.ExitCode = exitErr.ExitCode()
			} else {
				info.ExitCode = -1
			}
		} else {
			info.ExitCode = 0
		}

		close(rp.Done)
	}()

	return nil
}

func (m *Manager) Stop(appName string) error {
	m.mu.Lock()
	rp, ok := m.processes[appName]
	if !ok || rp.Info.Status != StatusRunning {
		m.mu.Unlock()
		return fmt.Errorf("应用 %q 未在运行", appName)
	}
	m.mu.Unlock()

	// 使用 platform-specific 的终止方法
	if err := terminateProcess(rp.Cmd.Process.Pid); err != nil {
		return fmt.Errorf("停止应用 %q 失败: %w", appName, err)
	}

	// 等待进程实际退出（最多5秒）
	select {
	case <-rp.Done:
		// 进程已退出
	case <-time.After(5 * time.Second):
		// 超时，强制终止
		rp.Cmd.Process.Kill()
		<-rp.Done
	}

	return nil
}

// ForceStop 强制终止进程树（使用 taskkill /F /T）
func (m *Manager) ForceStop(appName string) error {
	m.mu.Lock()
	rp, ok := m.processes[appName]
	if !ok || rp.Info.Status != StatusRunning {
		m.mu.Unlock()
		return fmt.Errorf("应用 %q 未在运行", appName)
	}
	m.mu.Unlock()

	// taskkill /F /T 会终止进程及其所有子进程
	cmd := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(rp.Cmd.Process.Pid))
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("强制停止应用 %q 失败: %w", appName, err)
	}
	<-rp.Done
	return nil
}

func (m *Manager) GetInfo(appName string) *ProcessInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if rp, ok := m.processes[appName]; ok {
		return rp.Info
	}

	// 应用已注册但从未启动
	app, err := m.Store.Get(appName)
	if err != nil {
		return nil
	}
	return &ProcessInfo{
		Config: app,
		Status: StatusStopped,
	}
}

func (m *Manager) GetAllInfo() []*ProcessInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	apps := m.Store.GetAll()
	infos := make([]*ProcessInfo, 0, len(apps))

	for _, app := range apps {
		if rp, ok := m.processes[app.Name]; ok {
			infos = append(infos, rp.Info)
		} else {
			infos = append(infos, &ProcessInfo{
				Config: app,
				Status: StatusStopped,
			})
		}
	}
	return infos
}

func (m *Manager) Delete(appName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查应用是否存在
	if _, err := m.Store.Get(appName); err != nil {
		return fmt.Errorf("应用 %q 不存在", appName)
	}

	// 如果正在运行，先停止
	if rp, ok := m.processes[appName]; ok && rp.Info.Status == StatusRunning {
		pid := rp.Info.PID
		m.mu.Unlock()
		if err := terminateProcess(pid); err != nil {
			return fmt.Errorf("停止应用 %q 失败: %w", appName, err)
		}
		// 等待进程退出（最多5秒）
		select {
		case <-rp.Done:
		case <-time.After(5 * time.Second):
		}
		m.mu.Lock()
	}

	// 从内存 map 中删除
	delete(m.processes, appName)

	// 从配置中移除并持久化
	if err := m.Store.Remove(appName); err != nil {
		return err
	}
	if err := m.Store.Save(); err != nil {
		return fmt.Errorf("保存配置失败: %w", err)
	}

	return nil
}

func appendEnv(env map[string]string) []string {
	result := os.Environ()
	for k, v := range env {
		result = append(result, k+"="+v)
	}
	return result
}
