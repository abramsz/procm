//go:build ignore

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// ANSI 颜色代码
const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
)

func success(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	fmt.Println(colorGreen + msg + colorReset)
}

func failure(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	fmt.Println(colorRed + msg + colorReset)
}

func info(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	fmt.Println(msg)
}

func warn(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	fmt.Println(colorYellow + msg + colorReset)
}

// elapsed 返回格式化的耗时字符串
func elapsed(start time.Time) string {
	return fmt.Sprintf("(%.2fs)", time.Since(start).Seconds())
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmd := os.Args[1]
	switch cmd {
	case "build":
		build()
	case "procm":
		buildProcm()
	case "procm-gui":
		buildProcmGUI()
	case "mockserver":
		buildMockserver()
	case "clean":
		clean()
	case "icon":
		icon()
	case "winres":
		winres()
	case "all":
		all()
	case "web":
		buildWeb()
	case "apps":
		buildApps()
	case "help", "-h", "--help":
		printHelp()
	default:
		failure("Unknown command: %s", cmd)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	info("Usage: go run tools/build.go [command]")
	info("")
	info("Commands:")
	info("  build       - Build procm.exe + procm-gui.exe")
	info("  procm       - Build procm.exe only (CLI)")
	info("  procm-gui   - Build procm-gui.exe only (GUI with tray)")
	info("  mockserver  - Build mockserver.exe")
	info("  clean       - Clean build artifacts")
	info("  icon        - Generate ICO from PNG")
	info("  winres      - Generate .syso resource files")
	info("  apps        - Build all apps (mockserver.exe)")
	info("  web         - Build web dashboard (yarn install && yarn build)")
	info("  all         - Full build: web -> icon -> winres -> build")
	info("  help        - Show this help message")
}

// build 编译 procm.exe 和 procm-gui.exe（winres 需单独调用）
func build() {
	buildProcm()
	buildProcmGUI()
}

// buildProcm 编译 procm.exe (纯 CLI 控制台程序)
func buildProcm() {
	env := os.Environ()
	goos := getEnvOrDefault(env, "GOOS", runtime.GOOS)
	goarch := getEnvOrDefault(env, "GOARCH", runtime.GOARCH)

	info("==> Compiling for %s/%s...", goos, goarch)

	start := time.Now()
	info("==> Building procm.exe (CLI)...")
	cmd := exec.Command("go", "build", "-o", "procm.exe", "./cmd/procm")
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		failure("[X] Build failed for procm.exe: %v", err)
		os.Exit(1)
	}
	success("[✓] Build successful: procm.exe %s", elapsed(start))
}

// buildProcmGUI 编译 procm-gui.exe (GUI 子系统，带系统托盘)
func buildProcmGUI() {
	env := os.Environ()
	goos := getEnvOrDefault(env, "GOOS", runtime.GOOS)
	goarch := getEnvOrDefault(env, "GOARCH", runtime.GOARCH)

	info("==> Compiling for %s/%s...", goos, goarch)

	start := time.Now()
	info("==> Building procm-gui.exe (GUI with tray)...")
	cmd := exec.Command("go", "build", "-ldflags", "-H windowsgui", "-o", "procm-gui.exe", "./cmd/procm-gui")
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		failure("[X] Build failed for procm-gui.exe: %v", err)
		os.Exit(1)
	}
	success("[✓] Build successful: procm-gui.exe %s", elapsed(start))
}

// clean 清理编译产物
func clean() {
	info("==> Cleaning build artifacts...")

	filesToRemove := []string{
		"procm.exe",
		"procm-gui.exe",
		"procm_console.exe",
		"*.syso",
	}

	for _, pattern := range filesToRemove {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			warn("[!] Error globbing %s: %v", pattern, err)
			continue
		}
		for _, file := range matches {
			if err := os.Remove(file); err != nil {
				failure("[!] Failed to remove %s: %v", file, err)
			} else {
				success("[✓] Removed: %s", file)
			}
		}
	}

	success("[✓] Clean complete")
}

// icon 调用 png2ico.go 从 PNG 生成 ICO
func icon() {
	start := time.Now()
	info("==> Generating ICO from PNG...")

	cmd := exec.Command("go", "run", "tools/png2ico.go")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		failure("[X] Icon generation failed: %v", err)
		os.Exit(1)
	}

	success("[✓] Icon generated: docs/procm.ico %s", elapsed(start))
}

// winres 运行 go-winres make 生成 .syso 资源文件
func winres() {
	start := time.Now()
	info("==> Generating Windows resources...")

	if !isWinresInstalled() {
		failure("[X] go-winres not found")
		failure("    Install with: go install github.com/tc-hib/go-winres@latest")
		os.Exit(1)
	}

	// go-winres make 在 cmd/procm-gui 目录下执行，为 procm-gui.exe 生成资源
	cmd := exec.Command("go-winres", "make")
	cmd.Dir = "cmd/procm-gui"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		failure("[X] Winres generation failed: %v", err)
		os.Exit(1)
	}

	success("[✓] Resources generated for procm-gui.exe %s", elapsed(start))
}

// all 完整流程：web -> icon -> winres -> build
func all() {
	start := time.Now()
	info("==> Running full build pipeline...")
	buildWeb()
	icon()
	buildWithWinres()
	success("\n[✓] All tasks completed successfully! %s", elapsed(start))
}

// buildWithWinres 先执行 winres 再执行 build
func buildWithWinres() {
	info("==> Building procm.exe and procm-gui.exe...")

	if !isWinresInstalled() {
		warn("[!] go-winres not found, skipping resource generation")
		warn("    Install with: go install github.com/tc-hib/go-winres@latest")
	} else {
		winres()
	}

	build()
}

// buildWeb 构建前端 web dashboard
func buildWeb() {
	start := time.Now()
	info("==> Building web dashboard...")

	// 检查 ui 目录是否存在
	if _, err := os.Stat("ui"); os.IsNotExist(err) {
		warn("[!] ui/ directory not found, skipping web build")
		return
	}

	// 执行 yarn install
	info("==> Running yarn install...")
	cmd := exec.Command("yarn", "install")
	cmd.Dir = "ui"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		failure("[X] yarn install failed: %v", err)
		os.Exit(1)
	}
	success("[✓] yarn install completed")

	// 执行 yarn build
	info("==> Running yarn build...")
	cmd = exec.Command("yarn", "build")
	cmd.Dir = "ui"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		failure("[X] yarn build failed: %v", err)
		os.Exit(1)
	}
	success("[✓] yarn build completed")
	success("[✓] Web dashboard build successful %s", elapsed(start))
}

// buildMockserver 编译 apps/mockserver/mockserver.exe
func buildMockserver() {
	start := time.Now()
	info("==> Building mockserver.exe...")

	cmd := exec.Command("go", "build", "-o", "apps/mockserver/mockserver.exe", "./apps/mockserver/")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		failure("[X] Build failed for mockserver.exe: %v", err)
		os.Exit(1)
	}
	success("[✓] Build successful: apps/mockserver/mockserver.exe %s", elapsed(start))
}

// buildApps 编译 apps 目录下的所有应用
func buildApps() {
	buildMockserver()
}

// isWinresInstalled 检查 go-winres 是否已安装
func isWinresInstalled() bool {
	_, err := exec.LookPath("go-winres")
	return err == nil
}

// getEnvOrDefault 从环境变量列表中获取指定变量，不存在则返回默认值
func getEnvOrDefault(env []string, key, defaultValue string) string {
	prefix := key + "="
	for _, e := range env {
		if len(e) > len(prefix) && e[:len(prefix)] == prefix {
			return e[len(prefix):]
		}
	}
	return defaultValue
}
