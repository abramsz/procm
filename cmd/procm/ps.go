package main

import (
	"encoding/json"
	"fmt"
	"os"

	"procm/internal/client"
)

func init() {
	register(&Command{
		Name:    "ps",
		Usage:   "",
		Desc:    "查看所有已注册应用的运行状态",
		MinArgs: 0,
		Run: func(args []string) {
			c := client.New()
			resp, err := c.ListApps()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if !resp.Success {
				fmt.Fprintln(os.Stderr, resp.Message)
				os.Exit(1)
			}

			var apps []map[string]interface{}
			if err := json.Unmarshal(resp.Data, &apps); err != nil {
				fmt.Fprintf(os.Stderr, "解析数据失败: %v\n", err)
				os.Exit(1)
			}

			printAppList(apps)
		},
	})
}
