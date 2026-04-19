package main

import (
	"encoding/json"
	"fmt"
	"os"

	"procm/internal/client"
)

func init() {
	register(&Command{
		Name:    "inspect",
		Usage:   "<app>",
		Desc:    "查看指定应用的详细信息，包括配置和运行时状态",
		MinArgs: 1,
		Run: func(args []string) {
			c := client.New()
			resp, err := c.InspectApp(args[0])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if !resp.Success {
				fmt.Fprintln(os.Stderr, resp.Message)
				os.Exit(1)
			}

			formatted, err := json.MarshalIndent(json.RawMessage(resp.Data), "", "  ")
			if err != nil {
				fmt.Println(string(resp.Data))
				return
			}
			fmt.Println(string(formatted))
		},
	})
}
