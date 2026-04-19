package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"
)

type Command struct {
	Name    string
	Usage   string
	Desc    string
	MinArgs int
	Run     func(args []string)
	Flags   func(*flag.FlagSet)
}

var commands []*Command

func register(cmd *Command) {
	commands = append(commands, cmd)
}

func Execute() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmdName := os.Args[1]

	// 处理 --help -h
	if cmdName == "--help" || cmdName == "-h" {
		if len(os.Args) == 2 {
			printHelp()
			return
		}
		cmdName = os.Args[2]
	}

	for _, cmd := range commands {
		if cmd.Name == cmdName {
			fs := flag.NewFlagSet(cmd.Name, flag.ContinueOnError)
			fs.Usage = func() {
				fmt.Printf("Usage: procm %s %s\n\n%s\n", cmd.Name, cmd.Usage, cmd.Desc)
				fs.PrintDefaults()
			}
			if cmd.Flags != nil {
				cmd.Flags(fs)
			}
			if err := fs.Parse(os.Args[2:]); err != nil {
				if err == flag.ErrHelp {
					return
				}
				os.Exit(1)
			}

			args := fs.Args()
			if cmd.MinArgs > 0 && len(args) < cmd.MinArgs {
				fmt.Fprintf(os.Stderr, "错误: %s 需要至少 %d 个参数\n", cmd.Name, cmd.MinArgs)
				fs.Usage()
				os.Exit(1)
			}

			cmd.Run(args)
			return
		}
	}

	if cmdName == "help" {
		printHelp()
		return
	}

	fmt.Fprintf(os.Stderr, "错误: 未知命令 '%s'\n\n", cmdName)
	printHelp()
	os.Exit(1)
}

func printHelp() {
	fmt.Println(`procm - 轻量级进程管理工具

使用方式:
  procm <命令> [参数]

可用命令:`)
	for _, cmd := range commands {
		fmt.Printf("  %-10s %s\n", cmd.Name, cmd.Desc)
	}
	fmt.Println(`
使用 "procm <命令> --help" 查看命令详细用法。
`)
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm%ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
	}
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	return fmt.Sprintf("%dd%dh", days, hours)
}

func parseEnvVars(envs []string) map[string]string {
	envMap := make(map[string]string)
	for _, e := range envs {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			envMap[parts[0]] = parts[1]
		}
	}
	return envMap
}

func printAppList(apps []map[string]interface{}) {
	if len(apps) == 0 {
		fmt.Println("没有已注册的应用。使用 'procm create' 注册应用。")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "NAME\tPID\tSTATUS\tUPTIME")
	fmt.Fprintln(w, "----\t---\t------\t------")

	for _, app := range apps {
		name := getString(app, "name")
		pid := "-"
		status := getString(app, "status")
		uptime := "-"

		if p, ok := app["pid"].(float64); ok && p > 0 {
			pid = fmt.Sprintf("%.0f", p)
		}
		if status == "running" {
			if started, ok := app["started_at"].(string); ok && started != "" {
				if t, err := time.Parse(time.RFC3339, started); err == nil {
					uptime = formatDuration(time.Since(t))
				}
			}
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, pid, status, uptime)
	}
	w.Flush()
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
