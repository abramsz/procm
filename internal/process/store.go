package process

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type AppStore struct {
	mu   sync.RWMutex
	path string
	Apps map[string]*AppConfig `json:"apps"`
}

func getDataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户目录失败: %w", err)
	}
	dir := filepath.Join(home, ".procm")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建数据目录失败: %w", err)
	}
	return dir, nil
}

func NewAppStore() (*AppStore, error) {
	dir, err := getDataDir()
	if err != nil {
		return nil, err
	}
	s := &AppStore{
		path: filepath.Join(dir, "apps.json"),
		Apps: make(map[string]*AppConfig),
	}
	s.Load()
	return s, nil
}

func (s *AppStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &s.Apps)
}

func (s *AppStore) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := json.MarshalIndent(s.Apps, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *AppStore) Add(app *AppConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.Apps[app.Name]; exists {
		return fmt.Errorf("应用 %q 已存在", app.Name)
	}
	s.Apps[app.Name] = app
	return nil
}

func (s *AppStore) Get(name string) (*AppConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	app, ok := s.Apps[name]
	if !ok {
		return nil, fmt.Errorf("应用 %q 不存在", name)
	}
	return app, nil
}

func (s *AppStore) GetAll() []*AppConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	apps := make([]*AppConfig, 0, len(s.Apps))
	for _, app := range s.Apps {
		apps = append(apps, app)
	}
	return apps
}

func (s *AppStore) Remove(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.Apps[name]; !exists {
		return fmt.Errorf("应用 %q 不存在", name)
	}
	delete(s.Apps, name)
	return nil
}

func (s *AppStore) Update(name string, app *AppConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.Apps[name]; !exists {
		return fmt.Errorf("应用 %q 不存在", name)
	}
	app.Name = name // 保持原名称
	s.Apps[name] = app
	return nil
}
