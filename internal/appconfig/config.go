// Package appconfig 管理客户端本地配置（不含任何密钥或令牌）。
package appconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const (
	SiteCenter    = "center"
	CenterBaseURL = "https://openapi-rdc.aliyuncs.com"
	// DefaultRedirectURI 是 OAuth 登录的本地回调地址（loopback），需与动态注册时一致。
	DefaultRedirectURI = "http://127.0.0.1:17890/callback"
)

// Config 是持久化在用户配置目录下的非敏感配置。
type Config struct {
	Site        string `json:"site"`
	BaseURL     string `json:"baseUrl"`
	ClientID    string `json:"clientId"`
	RedirectURI string `json:"redirectUri"`
	OrgID       string `json:"orgId"`
	OrgName     string `json:"orgName"`
	AllowSkip   bool   `json:"allowSkip"`
}

func Default() Config {
	return Config{
		Site:        SiteCenter,
		BaseURL:     CenterBaseURL,
		RedirectURI: DefaultRedirectURI,
	}
}

func (c *Config) fillDefaults() {
	d := Default()
	if c.Site == "" {
		c.Site = d.Site
	}
	if c.BaseURL == "" {
		c.BaseURL = d.BaseURL
	}
	if c.RedirectURI == "" {
		c.RedirectURI = d.RedirectURI
	}
}

func defaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "flowdeck", "config.json"), nil
}

// Store 提供并发安全的配置读写。
type Store struct {
	mu   sync.RWMutex
	path string // 为空表示仅内存存储
	cfg  Config
}

// OpenStore 打开用户配置目录下的配置；文件不存在时返回默认配置。
func OpenStore() (*Store, error) {
	p, err := defaultPath()
	if err != nil {
		return nil, err
	}
	return openStoreAt(p)
}

// NewMemoryStore 返回不落盘的 Store，用于配置文件损坏时的降级。
func NewMemoryStore() *Store {
	return &Store{cfg: Default()}
}

func openStoreAt(path string) (*Store, error) {
	s := &Store{path: path, cfg: Default()}
	if path == "" {
		return s, nil
	}
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return s, nil
	case err != nil:
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	cfg.fillDefaults()
	s.cfg = cfg
	return s, nil
}

func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

// Update 修改并持久化配置；fn 返回后自动补全默认值。
func (s *Store) Update(fn func(*Config)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := s.cfg
	fn(&cfg)
	cfg.fillDefaults()
	if s.path != "" {
		if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
			return err
		}
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(s.path, data, 0o600); err != nil {
			return err
		}
	}
	s.cfg = cfg
	return nil
}
