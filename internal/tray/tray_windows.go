//go:build windows

package tray

import (
	_ "embed"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"procm/internal/logger"

	"github.com/getlantern/systray"
)

const daemonAddr = "http://127.0.0.1:9876"

func init() {
	// Windows 上 systray 需要在主线程运行
	runtime.LockOSThread()
}

//go:embed icon.ico
var iconData []byte

// Run 启动系统托盘，阻塞直到用户退出
// 注意：systray.Run 必须在主线程调用（macOS 要求）
func Run(cb Callbacks) {
	systray.Run(func() {
		onReady(cb)
	}, func() {
		// 退出时的清理
	})
}

func onReady(cb Callbacks) {
	systray.SetTitle("procm")
	systray.SetTooltip("procm - 进程管理工具")

	// 设置图标
	systray.SetIcon(iconData)

	// 状态显示（顶部，禁用）
	mStatus := systray.AddMenuItem("Daemon: Checking...", "Daemon status")
	mStatus.Disable()

	systray.AddSeparator()

	// Open in Browser
	mBrowser := systray.AddMenuItem("Open in Browser", "Open web dashboard")

	// Daemon 控制菜单
	mStart := systray.AddMenuItem("Start Daemon", "Start the daemon")
	mRestart := systray.AddMenuItem("Restart Daemon", "Restart the daemon")
	mShutdown := systray.AddMenuItem("Shutdown Daemon", "Shutdown the daemon")

	systray.AddSeparator()

	// Open Logs Dir
	mLogsDir := systray.AddMenuItem("Open Logs Dir", "Open logs directory")

	// Exit
	mExit := systray.AddMenuItem("Exit", "Exit the application")

	// 启动状态监控 goroutine，传递菜单项引用以便动态更新
	go monitorDaemonStatus(mStatus, mStart, mRestart, mShutdown, mBrowser)

	go func() {
		for {
			select {
			case <-mBrowser.ClickedCh:
				openBrowser()
			case <-mStart.ClickedCh:
				startDaemon(&cb)
			case <-mRestart.ClickedCh:
				restartDaemon()
			case <-mShutdown.ClickedCh:
				shutdownDaemon()
				// 只关闭 daemon，不退出 tray
				if cb.OnShutdown != nil {
					cb.OnShutdown()
				}
			case <-mLogsDir.ClickedCh:
				openLogsDir()
			case <-mExit.ClickedCh:
				if cb.OnExit != nil {
					cb.OnExit()
				}
				systray.Quit()
				return
			}
		}
	}()
}

// monitorDaemonStatus 定期检测 daemon 状态并更新菜单文本和可用性
func monitorDaemonStatus(mStatus, mStart, mRestart, mShutdown, mBrowser *systray.MenuItem) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	updateStatus := func() {
		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Get(daemonAddr + "/api/health")
		if err != nil {
			mStatus.SetTitle("Daemon: Stopped")
			systray.SetTooltip("procm - 进程管理工具 (daemon 未运行)")
			// daemon 停止：Start 可用，其他不可用
			mStart.Enable()
			mRestart.Disable()
			mShutdown.Disable()
			mBrowser.Disable()
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			mStatus.SetTitle("Daemon: Running")
			systray.SetTooltip("procm - 进程管理工具 (运行中)")
			// daemon 运行中：Restart 和 Shutdown 可用，Start 不可用
			mStart.Disable()
			mRestart.Enable()
			mShutdown.Enable()
			mBrowser.Enable()
		} else {
			mStatus.SetTitle("Daemon: Error")
			systray.SetTooltip("procm - 进程管理工具 (daemon 异常)")
			// daemon 异常：全部禁用
			mStart.Disable()
			mRestart.Disable()
			mShutdown.Disable()
			mBrowser.Disable()
		}
	}

	// 立即执行一次
	updateStatus()

	for range ticker.C {
		updateStatus()
	}
}

func startDaemon(cb *Callbacks) {
	if cb.OnStart != nil {
		cb.OnStart()
	}
}

func restartDaemon() {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(daemonAddr+"/api/daemon/restart", "application/json", nil)
	if err != nil {
		fmt.Printf("重启 daemon 失败: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Daemon 重启指令已发送")
}

func shutdownDaemon() {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(daemonAddr+"/api/daemon/shutdown", "application/json", nil)
	if err != nil {
		fmt.Printf("关闭 daemon 失败: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Daemon 已关闭")
}

func openBrowser() {
	exec.Command("rundll32", "url.dll,FileProtocolHandler", "http://127.0.0.1:9876").Start()
}

func openLogsDir() {
	logDir, err := logger.GetLogDir()
	if err != nil {
		fmt.Printf("获取日志目录失败: %v\n", err)
		return
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", logDir)
	case "darwin":
		cmd = exec.Command("open", logDir)
	default:
		cmd = exec.Command("xdg-open", logDir)
	}
	cmd.Start()
}
