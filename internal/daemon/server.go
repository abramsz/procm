package daemon

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"procm/internal/process"
)

type Server struct {
	httpServer *http.Server
	handler    *Handler
	ShutdownCh chan struct{}
}

func NewServer(mgr *process.Manager) *Server {
	shutdownCh := make(chan struct{})
	h := NewHandler(mgr, shutdownCh)
	mux := http.NewServeMux()

	// 注册路由
	mux.HandleFunc("GET /api/health", h.Health)
	mux.HandleFunc("GET /api/apps", h.ListApps)
	mux.HandleFunc("POST /api/apps", h.CreateApp)
	mux.HandleFunc("GET /api/apps/{name}", h.InspectApp)
	mux.HandleFunc("POST /api/apps/{name}/start", h.StartApp)
	mux.HandleFunc("POST /api/apps/{name}/stop", h.StopApp)
	mux.HandleFunc("DELETE /api/apps/{name}", h.DeleteApp)
	mux.HandleFunc("PUT /api/apps/{name}", h.UpdateApp)
	mux.HandleFunc("GET /api/apps/{name}/logs", h.GetLogs)
	mux.HandleFunc("POST /api/daemon/shutdown", h.ShutdownDaemon)
	mux.HandleFunc("POST /api/daemon/restart", h.RestartDaemon)

	// 静态文件服务和 SPA fallback
	subFS, _ := fs.Sub(distFS, "dist")
	fileServer := http.FileServer(http.FS(subFS))

	// SPA fallback handler
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		// 尝试打开文件
		path := r.URL.Path
		if path == "/" {
			path = "index.html"
		} else {
			path = strings.TrimPrefix(path, "/")
		}

		// 检查文件是否存在
		if f, err := subFS.Open(path); err == nil {
			f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}

		// 不存在则 fallback 到 index.html（SPA 路由）
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})

	return &Server{
		httpServer: &http.Server{
			Addr:    "127.0.0.1:9876",
			Handler: mux,
		},
		handler:    h,
		ShutdownCh: shutdownCh,
	}
}

func (s *Server) Start() error {
	fmt.Println("Daemon 启动，监听 127.0.0.1:9876")
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("HTTP 服务启动失败: %w", err)
	}
	return nil
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(ctx)
}
