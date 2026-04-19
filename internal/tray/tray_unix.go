//go:build !windows

package tray

import "fmt"

// Run 在非 Windows 平台上，系统托盘不可用，直接打印提示
func Run(cb Callbacks) {
	fmt.Println("System tray is not supported on this platform")
	fmt.Println("Use 'procm daemon' to run in terminal mode")
	// 阻塞等待（因为调用方期望 Run 是阻塞的）
	select {}
}
