package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"procm/internal/logger"
	"procm/internal/process"
)

type Handler struct {
	mgr        *process.Manager
	shutdownCh chan struct{}
}

func NewHandler(mgr *process.Manager, shutdownCh chan struct{}) *Handler {
	return &Handler{mgr: mgr, shutdownCh: shutdownCh}
}

// 通用 JSON 响应
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

// GET /api/health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "procm daemon is running",
	})
}

// GET /api/apps
func (h *Handler) ListApps(w http.ResponseWriter, r *http.Request) {
	infos := h.mgr.GetAllInfo()
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    infos,
	})
}

// POST /api/apps — 注册新应用
func (h *Handler) CreateApp(w http.ResponseWriter, r *http.Request) {
	var app process.AppConfig
	if err := json.NewDecoder(r.Body).Decode(&app); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "请求格式错误: " + err.Error(),
		})
		return
	}

	if app.Name == "" || app.Command == "" {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "name 和 command 为必填字段",
		})
		return
	}

	if err := h.mgr.Store.Add(&app); err != nil {
		writeJSON(w, http.StatusConflict, Response{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	if err := h.mgr.Store.Save(); err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "保存配置失败: " + err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, Response{
		Success: true,
		Message: "应用 \"" + app.Name + "\" 已注册",
		Data:    app,
	})
}

// GET /api/apps/{name}
func (h *Handler) InspectApp(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	info := h.mgr.GetInfo(name)
	if info == nil {
		writeJSON(w, http.StatusNotFound, Response{
			Success: false,
			Message: "应用 \"" + name + "\" 不存在",
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    info,
	})
}

// POST /api/apps/{name}/start
func (h *Handler) StartApp(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := h.mgr.Start(name); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "应用 \"" + name + "\" 已启动",
	})
}

// POST /api/apps/{name}/stop
func (h *Handler) StopApp(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := h.mgr.Stop(name); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "应用 \"" + name + "\" 已停止",
	})
}

// DELETE /api/apps/{name}
func (h *Handler) DeleteApp(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := h.mgr.Delete(name); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: fmt.Sprintf("应用 %q 已删除", name),
	})
}

// PUT /api/apps/{name}
func (h *Handler) UpdateApp(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	var app process.AppConfig
	if err := json.NewDecoder(r.Body).Decode(&app); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "请求格式错误: " + err.Error(),
		})
		return
	}

	if app.Command == "" {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "command 为必填字段",
		})
		return
	}

	if err := h.mgr.Store.Update(name, &app); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	if err := h.mgr.Store.Save(); err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "保存配置失败: " + err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: fmt.Sprintf("应用 %q 已更新", name),
		Data:    app,
	})
}

// GET /api/apps/{name}/logs?lines=50&follow=false
func (h *Handler) GetLogs(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	// 检查应用是否存在
	if _, err := h.mgr.Store.Get(name); err != nil {
		writeJSON(w, http.StatusNotFound, Response{
			Success: false,
			Message: "应用 \"" + name + "\" 不存在",
		})
		return
	}

	linesStr := r.URL.Query().Get("lines")
	lines := 50
	if linesStr != "" {
		if n, err := strconv.Atoi(linesStr); err == nil && n > 0 {
			lines = n
		}
	}

	follow := r.URL.Query().Get("follow") == "true"

	if !follow {
		// 非 follow 模式：返回最后 N 行
		logLines, err := logger.ReadLastLines(name, lines)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Response{
				Success: false,
				Message: "读取日志失败: " + err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusOK, Response{
			Success: true,
			Data:    logLines,
		})
		return
	}

	// follow 模式：使用 SSE 持续推送
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "不支持流式传输",
		})
		return
	}

	// 先发送最后 N 行作为初始内容
	logLines, _ := logger.ReadLastLines(name, lines)
	for _, line := range logLines {
		fmt.Fprintf(w, "data: %s\n\n", line)
	}
	flusher.Flush()

	// 持续跟踪
	ch := make(chan string, 100)
	ctx := r.Context()

	go logger.Follow(ctx, name, ch)

	for {
		select {
		case <-ctx.Done():
			return
		case line := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", line)
			flusher.Flush()
		}
	}
}

// POST /api/daemon/shutdown
func (h *Handler) ShutdownDaemon(w http.ResponseWriter, r *http.Request) {
	// 停止所有运行中的应用（同步等待）
	for _, info := range h.mgr.GetAllInfo() {
		if info.Status == process.StatusRunning {
			h.mgr.Stop(info.Config.Name)
		}
	}

	// 返回成功响应
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Daemon 已关闭",
	})

	// 通知 Server 关闭
	close(h.shutdownCh)
}

// POST /api/daemon/restart
func (h *Handler) RestartDaemon(w http.ResponseWriter, r *http.Request) {
	// 保存当前运行的应用名称
	runningApps := []string{}
	for _, info := range h.mgr.GetAllInfo() {
		if info.Status == process.StatusRunning {
			runningApps = append(runningApps, info.Config.Name)
		}
	}

	// 停止所有运行中的应用
	for _, name := range runningApps {
		h.mgr.Stop(name)
	}

	// 重新加载 apps.json
	if err := h.mgr.Store.Load(); err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Message: "重新加载配置失败: " + err.Error(),
		})
		return
	}

	// 重新启动之前运行的应用
	for _, name := range runningApps {
		h.mgr.Start(name)
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Daemon 已重启",
	})
}
