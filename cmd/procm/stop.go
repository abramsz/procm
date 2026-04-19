package main

import (
	"fmt"
	"os"

	"procm/internal/client"
)

func init() {
	register(&Command{
		Name:    "stop",
		Usage:   "<app>",
		Desc:    "停止指定的正在运行的应用",
		MinArgs: 1,
		Run: func(args []string) {
			c := client.New()
			resp, err := c.StopApp(args[0])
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
