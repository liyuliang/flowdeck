// Package projectcheck 以原生 Go 实现 Git 提交收集与 AI 功能粒度总结报告。
package projectcheck

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"flowdeck/internal/secret"
)

type AIConfig struct {
	Provider           string  `json:"provider"`
	BaseURL            string  `json:"baseUrl"`
	APIKey             string  `json:"apiKey,omitempty"`
	APIKeyEnv          string  `json:"apiKeyEnv"`
	Model              string  `json:"model"`
	MaxTokens          int     `json:"maxTokens"`
	Temperature        float64 `json:"temperature"`
	SystemPrompt       string  `json:"systemPrompt,omitempty"`
	UserPromptTemplate string  `json:"userPromptTemplate,omitempty"`
}

type Schedule struct {
	PeriodDays    int  `json:"periodDays"`
	AlignToMonday bool `json:"alignToMonday"`
}

type Project struct {
	Name           string `json:"name"`
	RepoPath       string `json:"repoPath"`
	OutputDir      string `json:"outputDir"`
	Branches       string `json:"branches"`
	ExcludeMerges  bool   `json:"excludeMerges"`
}

type ReportConfig struct {
	Language        string `json:"language"`
	FilenamePattern string `json:"filenamePattern"`
	Title           string `json:"title"`
}

type Config struct {
	AI        AIConfig          `json:"ai"`
	Schedule  Schedule          `json:"schedule"`
	Projects  []Project         `json:"projects"`
	AuthorMap map[string]string `json:"authorMap"`
	Report    ReportConfig      `json:"report"`
}

func DefaultConfig() Config {
	return Config{
		AI: AIConfig{
			Provider: "anthropic", BaseURL: "https://api.anthropic.com",
			APIKeyEnv: "ANTHROPIC_API_KEY", Model: "Nova", MaxTokens: 4096, Temperature: 0.3,
		},
		Schedule:  Schedule{PeriodDays: 14, AlignToMonday: true},
		Projects:  []Project{},
		AuthorMap: map[string]string{},
		Report:    ReportConfig{Language: "zh-CN", FilenamePattern: "{since}_{until}.md", Title: "{projectName} 双周报"},
	}
}

func (c *Config) fillDefaults() {
	d := DefaultConfig()
	if c.AI.Provider == "" {
		c.AI.Provider = d.AI.Provider
	}
	if c.AI.BaseURL == "" {
		c.AI.BaseURL = d.AI.BaseURL
	}
	if c.AI.Model == "" {
		c.AI.Model = d.AI.Model
	}
	if c.AI.MaxTokens <= 0 {
		c.AI.MaxTokens = d.AI.MaxTokens
	}
	if c.AI.APIKeyEnv == "" {
		c.AI.APIKeyEnv = d.AI.APIKeyEnv
	}
	if c.Schedule.PeriodDays <= 0 {
		c.Schedule.PeriodDays = d.Schedule.PeriodDays
	}
	if c.Report.Language == "" {
		c.Report.Language = d.Report.Language
	}
	if c.Report.Title == "" {
		c.Report.Title = d.Report.Title
	}
	if c.Projects == nil {
		c.Projects = []Project{}
	}
	if c.AuthorMap == nil {
		c.AuthorMap = map[string]string{}
	}
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "flowdeck", "projectcheck.json"), nil
}

// LoadConfig 读取本地配置；文件不存在时返回默认配置。
func LoadConfig(path string) (Config, error) {
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return DefaultConfig(), err
		}
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		c := DefaultConfig()
		return c, nil
	}
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return Config{}, err
	}
	c.fillDefaults()
	return c, nil
}

// SaveConfig 保存配置，API Key 不写入文件。
func SaveConfig(path string, c Config) error {
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	c.AI.APIKey = ""
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

// ImportConfig 导入 projectcheck 风格配置（不落盘 API Key）。
func ImportConfig(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return Config{}, err
	}
	c.fillDefaults()
	c.AI.APIKey = ""
	return c, nil
}

// ResolveAPIKey 优先读环境变量，其次读系统凭据管理器。
func ResolveAPIKey(cfg Config) string {
	if cfg.AI.APIKey != "" {
		return cfg.AI.APIKey
	}
	if cfg.AI.APIKeyEnv != "" {
		if v := os.Getenv(cfg.AI.APIKeyEnv); v != "" {
			return v
		}
	}
	key, _ := secret.LoadAPIKey(cfg.AI.BaseURL)
	return key
}

// SaveAPIKey 把 AI Key 保存到系统凭据管理器。
func SaveAPIKey(cfg Config, key string) error {
	if cfg.AI.BaseURL == "" {
		return errors.New("请先设置 AI BaseURL")
	}
	return secret.SaveAPIKey(cfg.AI.BaseURL, key)
}

// ClearAPIKey 删除凭据管理器中的 AI Key。
func ClearAPIKey(cfg Config) error {
	return secret.DeleteAPIKey(cfg.AI.BaseURL)
}

// HasAPIKey 判断是否已配置可用 Key。
func HasAPIKey(cfg Config) bool { return ResolveAPIKey(cfg) != "" }
