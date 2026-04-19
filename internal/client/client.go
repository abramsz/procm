package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const DefaultAddr = "http://127.0.0.1:9876"

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type Response struct {
	Success bool            `json:"success"`
	Message string          `json:"message,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func New() *Client {
	return &Client{
		baseURL: DefaultAddr,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) get(path string) (*Response, error) {
	resp, err := c.httpClient.Get(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("无法连接到 daemon，请确保 procm daemon 已启动: %w", err)
	}
	defer resp.Body.Close()
	return parseResponse(resp)
}

func (c *Client) post(path string, body interface{}) (*Response, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, err
		}
	}
	resp, err := c.httpClient.Post(c.baseURL+path, "application/json", &buf)
	if err != nil {
		return nil, fmt.Errorf("无法连接到 daemon，请确保 procm daemon 已启动: %w", err)
	}
	defer resp.Body.Close()
	return parseResponse(resp)
}

func (c *Client) delete(path string) (*Response, error) {
	req, err := http.NewRequest(http.MethodDelete, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("无法连接到 daemon，请确保 procm daemon 已启动: %w", err)
	}
	defer resp.Body.Close()
	return parseResponse(resp)
}

func (c *Client) GetStream(path string) (io.ReadCloser, error) {
	resp, err := c.httpClient.Get(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("无法连接到 daemon: %w", err)
	}
	return resp.Body, nil
}

func parseResponse(resp *http.Response) (*Response, error) {
	var r Response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return &r, nil
}

// 便捷方法
func (c *Client) Health() (*Response, error) {
	return c.get("/api/health")
}

func (c *Client) ListApps() (*Response, error) {
	return c.get("/api/apps")
}

func (c *Client) CreateApp(app interface{}) (*Response, error) {
	return c.post("/api/apps", app)
}

func (c *Client) InspectApp(name string) (*Response, error) {
	return c.get("/api/apps/" + name)
}

func (c *Client) StartApp(name string) (*Response, error) {
	return c.post("/api/apps/"+name+"/start", nil)
}

func (c *Client) StopApp(name string) (*Response, error) {
	return c.post("/api/apps/"+name+"/stop", nil)
}

func (c *Client) DeleteApp(name string) (*Response, error) {
	return c.delete("/api/apps/" + name)
}

func (c *Client) GetLogs(name string, lines int, follow bool) (*Response, error) {
	path := fmt.Sprintf("/api/apps/%s/logs?lines=%d&follow=%v", name, lines, follow)
	return c.get(path)
}

func (c *Client) ShutdownDaemon() (*Response, error) {
	return c.post("/api/daemon/shutdown", nil)
}

func (c *Client) RestartDaemon() (*Response, error) {
	return c.post("/api/daemon/restart", nil)
}
