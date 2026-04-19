package logger

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func GetLogDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户目录失败: %w", err)
	}
	logDir := filepath.Join(home, ".procm", "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return "", fmt.Errorf("创建日志目录失败: %w", err)
	}
	return logDir, nil
}

func GetLogFile(appName string) (*os.File, error) {
	logDir, err := GetLogDir()
	if err != nil {
		return nil, err
	}
	logPath := filepath.Join(logDir, appName+".log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件失败: %w", err)
	}
	return f, nil
}

func GetLogPath(appName string) (string, error) {
	logDir, err := GetLogDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(logDir, appName+".log"), nil
}

// ReadLastLines 读取日志文件的最后 n 行
func ReadLastLines(appName string, n int) ([]string, error) {
	logPath, err := GetLogPath(appName)
	if err != nil {
		return nil, err
	}

	f, err := os.Open(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("打开日志文件失败: %w", err)
	}
	defer f.Close()

	// 从文件末尾向前读取
	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}

	fileSize := stat.Size()
	if fileSize == 0 {
		return []string{}, nil
	}

	// 逐块从末尾向前读取，收集行
	lines := make([]string, 0, n)
	bufSize := int64(4096)
	offset := fileSize
	leftover := ""

	for offset > 0 && len(lines) < n {
		readSize := bufSize
		if offset < readSize {
			readSize = offset
		}
		offset -= readSize

		buf := make([]byte, readSize)
		_, err := f.ReadAt(buf, offset)
		if err != nil && err != io.EOF {
			return nil, err
		}

		chunk := string(buf) + leftover
		leftover = ""

		// 按行分割
		linesPart := splitLines(chunk)

		if offset > 0 {
			// 第一个元素可能是不完整的行
			leftover = linesPart[0]
			linesPart = linesPart[1:]
		}

		// 逆序添加
		for i := len(linesPart) - 1; i >= 0; i-- {
			if linesPart[i] != "" || (i > 0) {
				lines = append([]string{linesPart[i]}, lines...)
			}
		}
	}

	if leftover != "" && len(lines) < n {
		lines = append([]string{leftover}, lines...)
	}

	// 只返回最后 n 行
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}

	return lines, nil
}

// splitLines 按换行符分割字符串
func splitLines(s string) []string {
	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(s))
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

// Follow 持续跟踪日志文件新增内容
func Follow(ctx context.Context, appName string, ch chan<- string) error {
	logPath, err := GetLogPath(appName)
	if err != nil {
		return err
	}

	f, err := os.Open(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			// 文件不存在，等待创建
			f, err = waitForFile(ctx, logPath)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("打开日志文件失败: %w", err)
		}
	}
	defer f.Close()

	// 跳到文件末尾
	f.Seek(0, io.SeekEnd)

	reader := bufio.NewReader(f)

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					// 没有新内容，等待一会
					time.Sleep(200 * time.Millisecond)
					continue
				}
				return err
			}
			// 去除末尾换行
			line = strings.TrimRight(line, "\r\n")
			ch <- line
		}
	}
}

func waitForFile(ctx context.Context, path string) (*os.File, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			f, err := os.Open(path)
			if err == nil {
				return f, nil
			}
			time.Sleep(500 * time.Millisecond)
		}
	}
}
