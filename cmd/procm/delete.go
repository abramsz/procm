package main

import (
	"fmt"
	"os"

	"procm/internal/client"
)

func init() {
	register(&Command{
		Name:    "delete",
		Usage:   "<app>",
		Desc:    "删除指定的应用及其配置",
		MinArgs: 1,
		Run: func(args []string) {
			c := client.New()
			resp, err := c.DeleteApp(args[0])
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
