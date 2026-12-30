package main

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"flowdeck/internal/projectcheck"
)

type CheckConfigView struct {
	Config projectcheck.Config `json:"config"`
	HasKey bool                `json:"hasKey"`
}

type CheckReportRequest struct {
	ProjectName   string `json:"projectName"`
	RepoPath      string `json:"repoPath"`
	Since         string `json:"since"`
	Until         string `json:"until"`
	Branches      string `json:"branches"`
	ExcludeMerges bool   `json:"excludeMerges"`
	OutputDir     string `json:"outputDir"`
}

type CheckReportView struct {
	Markdown    string `json:"markdown"`
	Path        string `json:"path"`
	Since       string `json:"since"`
	Until       string `json:"until"`
	CommitCount int    `json:"commitCount"`
	Fallback    bool   `json:"fallback"`
	Message     string `json:"message"`
}

// GetCheckConfig 返回提交总结配置与是否已保存 AI Key（不返回 Key 本身）。
func (a *App) GetCheckConfig() (*CheckConfigView, error) {
	cfg, err := projectcheck.LoadConfig("")
	if err != nil {
		return nil, err
	}
	return &CheckConfigView{Config: cfg, HasKey: projectcheck.HasAPIKey(cfg)}, nil
}

// SaveCheckConfig 保存提交总结配置（API Key 不落盘）。
func (a *App) SaveCheckConfig(cfg projectcheck.Config) error {
	return projectcheck.SaveConfig("", cfg)
}

// ImportCheckConfig 导入 projectcheck 风格配置并保存到 FlowDeck（不导入明文 Key）。
func (a *App) ImportCheckConfig(path string) (*CheckConfigView, error) {
	cfg, err := projectcheck.ImportConfig(path)
	if err != nil {
		return nil, err
	}
	if err := projectcheck.SaveConfig("", cfg); err != nil {
		return nil, err
	}
	return &CheckConfigView{Config: cfg, HasKey: projectcheck.HasAPIKey(cfg)}, nil
}

// SaveCheckAPIKey 将 AI Key 存入系统凭据管理器。
func (a *App) SaveCheckAPIKey(baseURL, key string) error {
	cfg, err := projectcheck.LoadConfig("")
	if err != nil {
		return err
	}
	if strings.TrimSpace(baseURL) != "" {
		cfg.AI.BaseURL = strings.TrimSpace(baseURL)
	}
	cfg.AI.APIKey = ""
	if err := projectcheck.SaveConfig("", cfg); err != nil {
		return err
	}
	return projectcheck.SaveAPIKey(cfg, strings.TrimSpace(key))
}

// ClearCheckAPIKey 清除凭据管理器中的 AI Key。
func (a *App) ClearCheckAPIKey() error {
	cfg, err := projectcheck.LoadConfig("")
	if err != nil {
		return err
	}
	return projectcheck.ClearAPIKey(cfg)
}

// GenerateCheckReport 收集提交并生成功能粒度报告。
func (a *App) GenerateCheckReport(req CheckReportRequest) (*CheckReportView, error) {
	cfg, err := projectcheck.LoadConfig("")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 7*time.Minute)
	defer cancel()
	rep, err := projectcheck.Generate(ctx, cfg, projectcheck.GenerateRequest{
		ProjectName: req.ProjectName, RepoPath: req.RepoPath, Since: req.Since, Until: req.Until,
		Branches: req.Branches, ExcludeMerges: req.ExcludeMerges, OutputDir: req.OutputDir,
	})
	if err != nil {
		return nil, err
	}
	if a.db != nil {
		res := "ok"
		if rep.Fallback {
			res = "fallback"
		}
		a.db.AddAudit("check_report", req.ProjectName, rep.Path, res)
	}
	return &CheckReportView{
		Markdown: rep.Markdown, Path: rep.Path, Since: rep.Since, Until: rep.Until,
		CommitCount: rep.CommitCount, Fallback: rep.Fallback, Message: rep.Message,
	}, nil
}

// ListCheckReports 列出本地生成的报告文件。
func (a *App) ListCheckReports(projectName, outputDir string) ([]projectcheck.ReportInfo, error) {
	return projectcheck.ListReports(projectName, outputDir)
}

// OpenCheckReportDir 在浏览器中打开本地报告目录（跨平台，不依赖固定系统命令）。
func (a *App) OpenCheckReportDir(projectName string) error {
	dir, err := projectcheck.DefaultReportDir(projectName)
	if err != nil {
		return err
	}
	runtime.BrowserOpenURL(a.ctx, "file:///"+filepath.ToSlash(dir))
	return nil
}
