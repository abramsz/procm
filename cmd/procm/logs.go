package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"procm/internal/client"
)

var logsFollow bool
var logsLines int

func init() {
	register(&Command{
		Name:    "logs",
		Usage:   "<app>",
		Desc:    "查看指定应用的日志输出",
		MinArgs: 1,
		Flags: func(fs *flag.FlagSet) {
			fs.BoolVar(&logsFollow, "follow", false, "持续跟踪日志输出")
			fs.BoolVar(&logsFollow, "f", false, "持续跟踪日志输出（短选项）")
			fs.IntVar(&logsLines, "lines", 50, "显示最后 N 行")
			fs.IntVar(&logsLines, "n", 50, "显示最后 N 行（短选项）")
		},
		Run: func(args []string) {
			c := client.New()
			appName := args[0]

			if logsFollow {
				path := fmt.Sprintf("/api/apps/%s/logs?lines=%d&follow=true", appName, logsLines)
				body, err := c.GetStream(path)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				defer body.Close()

				scanner := bufio.NewScanner(body)
				for scanner.Scan() {
					line := scanner.Text()
					if strings.HasPrefix(line, "data: ") {
						fmt.Println(line[6:])
					}
				}
			} else {
				resp, err := c.GetLogs(appName, logsLines, false)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				if !resp.Success {
					fmt.Fprintln(os.Stderr, resp.Message)
					os.Exit(1)
				}

				var lines []string
				if err := json.Unmarshal(resp.Data, &lines); err != nil {
					fmt.Fprintf(os.Stderr, "解析日志数据失败: %v\n", err)
					os.Exit(1)
				}
				for _, line := range lines {
					fmt.Println(line)
				}
			}
		},
	})
}
