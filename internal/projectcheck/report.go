package projectcheck

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type GenerateRequest struct {
	ProjectName   string `json:"projectName"`
	RepoPath      string `json:"repoPath"`
	Since         string `json:"since"`
	Until         string `json:"until"`
	Branches      string `json:"branches"`
	ExcludeMerges bool   `json:"excludeMerges"`
	OutputDir     string `json:"outputDir"`
}

type Report struct {
	Markdown    string `json:"markdown"`
	Path        string `json:"path"`
	Since       string `json:"since"`
	Until       string `json:"until"`
	CommitCount int    `json:"commitCount"`
	Fallback    bool   `json:"fallback"`
	Message     string `json:"message"`
}

type ReportInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

func normalizeDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len(s) == 8 {
		if _, err := time.Parse("20060102", s); err == nil {
			return s[:4] + "-" + s[4:6] + "-" + s[6:], nil
		}
	}
	if err := ValidateDate(s); err != nil {
		return "", err
	}
	return s, nil
}

// DateRange 返回周期起止（YYYY-MM-DD）；自定义优先，否则按 periodDays 与周一对齐计算。
func DateRange(now time.Time, sch Schedule, since, until string) (string, string, error) {
	if strings.TrimSpace(since) != "" || strings.TrimSpace(until) != "" {
		if strings.TrimSpace(since) == "" || strings.TrimSpace(until) == "" {
			return "", "", errors.New("请填写完整日期范围")
		}
		s, err := normalizeDate(since)
		if err != nil {
			return "", "", err
		}
		e, err := normalizeDate(until)
		if err != nil {
			return "", "", err
		}
		if s > e {
			return "", "", errors.New("起始日期不能晚于结束日期")
		}
		return s, e, nil
	}
	days := sch.PeriodDays
	if days <= 0 {
		days = 14
	}
	end := now
	start := end.AddDate(0, 0, -(days - 1))
	if sch.AlignToMonday {
		wd := int(start.Weekday())
		if wd == 0 {
			wd = 7
		}
		start = start.AddDate(0, 0, -(wd - 1))
	}
	return start.Format("2006-01-02"), end.Format("2006-01-02"), nil
}

// DefaultReportDir 返回本地默认报告目录。
func DefaultReportDir(projectName string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	if projectName == "" {
		return filepath.Join(dir, "flowdeck", "reports"), nil
	}
	return filepath.Join(dir, "flowdeck", "reports", projectName), nil
}

func fallbackMarkdown(commits []Commit) string {
	var sb strings.Builder
	sb.WriteString("> AI 总结失败，以下为原始提交列表\n\n")
	byAuthor := map[string][]Commit{}
	authors := []string{}
	for _, c := range commits {
		if _, ok := byAuthor[c.Author]; !ok {
			authors = append(authors, c.Author)
		}
		byAuthor[c.Author] = append(byAuthor[c.Author], c)
	}
	sort.Strings(authors)
	for _, author := range authors {
		sb.WriteString("## " + author + "\n\n")
		for _, c := range byAuthor[author] {
			sb.WriteString("- [" + c.Date + "] " + c.Message + "\n")
		}
		sb.WriteString("\n---\n\n")
	}
	return sb.String()
}

// Generate 收集提交、调用 AI 总结并写入 Markdown 报告（失败降级原始列表）。
func Generate(ctx context.Context, cfg Config, req GenerateRequest) (*Report, error) {
	if strings.TrimSpace(req.RepoPath) == "" {
		return nil, errors.New("请选择本地仓库路径")
	}
	since, until, err := DateRange(time.Now(), cfg.Schedule, req.Since, req.Until)
	if err != nil {
		return nil, err
	}
	endExclusive, _ := time.Parse("2006-01-02", until)
	gitUntil := endExclusive.AddDate(0, 0, 1).Format("2006-01-02")
	name := strings.TrimSpace(req.ProjectName)
	if name == "" {
		name = filepath.Base(req.RepoPath)
	}
	commits, err := CollectCommits(ctx, req.RepoPath, since, gitUntil, req.Branches, req.ExcludeMerges, cfg.AuthorMap)
	if err != nil {
		return nil, err
	}
	if len(commits) == 0 {
		return &Report{Since: since, Until: until, Message: "本周期无提交"}, nil
	}
	apiKey := ResolveAPIKey(cfg)
	var body string
	fallback := false
	var aiErr error
	if apiKey == "" {
		aiErr = errors.New("AI API Key 未配置")
	} else {
		body, aiErr = SummarizeWithRetry(ctx, cfg.AI, apiKey, name, since, until, FormatCommitsForAI(commits))
	}
	if aiErr != nil {
		fallback = true
		body = fallbackMarkdown(commits)
	}
	title := cfg.Report.Title
	if title == "" {
		title = "{projectName} 双周报"
	}
	title = strings.ReplaceAll(title, "{projectName}", name)
	var sb strings.Builder
	sb.WriteString("# " + title + "\n\n")
	sb.WriteString("**周期**: " + since + " ~ " + until + "\n\n")
	sb.WriteString("**生成时间**: " + time.Now().Format("2006-01-02 15:04:05") + "\n\n")
	sb.WriteString("---\n\n")
	sb.WriteString(body)
	if !strings.HasSuffix(body, "\n") {
		sb.WriteString("\n")
	}
	md := sb.String()

	outDir := strings.TrimSpace(req.OutputDir)
	if outDir == "" {
		for _, p := range cfg.Projects {
			if p.Name == name && p.OutputDir != "" {
				outDir = p.OutputDir
				break
			}
		}
	}
	if outDir == "" {
		outDir, err = DefaultReportDir(name)
		if err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(outDir, 0700); err != nil {
		return nil, err
	}
	untilCompact := strings.ReplaceAll(until, "-", "")
	file := filepath.Join(outDir, untilCompact+".md")
	if err := os.WriteFile(file, []byte(md), 0600); err != nil {
		return nil, err
	}
	msg := ""
	if fallback {
		msg = "AI 总结失败，已输出原始提交列表"
	}
	return &Report{Markdown: md, Path: file, Since: since, Until: until, CommitCount: len(commits), Fallback: fallback, Message: msg}, nil
}

// ListReports 列出本地报告文件（按修改时间倒序）。
func ListReports(projectName, outputDir string) ([]ReportInfo, error) {
	dir := outputDir
	if dir == "" {
		var err error
		dir, err = DefaultReportDir(projectName)
		if err != nil {
			return nil, err
		}
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []ReportInfo{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []ReportInfo{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, ReportInfo{Name: e.Name(), Path: filepath.Join(dir, e.Name()), Size: info.Size(), ModTime: info.ModTime().UnixMilli()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModTime > out[j].ModTime })
	return out, nil
}
