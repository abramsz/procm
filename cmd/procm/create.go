package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"procm/internal/client"
)

var createName, createCommand, createDir string
var createArgs string
var createEnv string

func init() {
	register(&Command{
		Name:    "create",
		Usage:   "<必填参数>",
		Desc:    "注册一个新应用到 procm（不会自动启动）",
		MinArgs: 0,
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&createName, "name", "", "应用名称（必填）")
			fs.StringVar(&createCommand, "command", "", "启动命令（必填）")
			fs.StringVar(&createArgs, "args", "", "命令参数（逗号分隔）")
			fs.StringVar(&createDir, "dir", "", "工作目录")
			fs.StringVar(&createEnv, "env", "", "环境变量（多个 KEY=VALUE 用逗号分隔）")
		},
		Run: func(args []string) {
			if createName == "" || createCommand == "" {
				fmt.Fprintln(os.Stderr, "--name 和 --command 为必填参数")
				os.Exit(1)
			}

			app := map[string]interface{}{
				"name":    createName,
				"command": createCommand,
			}
			if createArgs != "" {
				app["args"] = strings.Split(createArgs, ",")
			}
			if createDir != "" {
				app["dir"] = createDir
			}
			if createEnv != "" {
				envPairs := strings.Split(createEnv, ",")
				app["env"] = parseEnvVars(envPairs)
			}

			c := client.New()
			resp, err := c.CreateApp(app)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if !resp.Success {
				fmt.Fprintln(os.Stderr, resp.Message)
				os.Exit(1)
			}
			fmt.Println(resp.Message)
		},
	})
}
