package projectcheck

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type Commit struct {
	Hash    string `json:"hash"`
	Author  string `json:"author"`
	Date    string `json:"date"`
	Message string `json:"message"`
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
var branchRe = regexp.MustCompile(`^[A-Za-z0-9_./:@^~*+-]+$`)

// ValidateDate 校验 git 日期参数格式，避免注入额外 git 选项。
func ValidateDate(s string) error {
	if !dateRe.MatchString(s) {
		return errors.New("日期格式应为 YYYY-MM-DD")
	}
	return nil
}

func branchArgs(branches string) ([]string, error) {
	s := strings.TrimSpace(branches)
	if s == "" {
		return []string{"--all"}, nil
	}
	out := []string{}
	for _, tok := range strings.Fields(s) {
		if tok != "--all" {
			if strings.HasPrefix(tok, "-") || !branchRe.MatchString(tok) {
				return nil, fmt.Errorf("无效分支参数: %s", tok)
			}
		}
		out = append(out, tok)
	}
	return out, nil
}

// CollectCommits 调用本地 git log 收集提交，应用作者映射与去重。
func CollectCommits(ctx context.Context, repoPath, since, until, branches string, excludeMerges bool, authorMap map[string]string) ([]Commit, error) {
	if err := ValidateDate(since); err != nil {
		return nil, err
	}
	if err := ValidateDate(until); err != nil {
		return nil, err
	}
	bargs, err := branchArgs(branches)
	if err != nil {
		return nil, err
	}
	args := []string{"-C", repoPath, "log"}
	args = append(args, bargs...)
	if excludeMerges {
		args = append(args, "--no-merges")
	}
	args = append(args, "--since="+since, "--until="+until, "--format=%H|%an|%ad|%s", "--date=short")
	cmd := exec.CommandContext(ctx, "git", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if strings.Contains(stderr.String(), "not a git repository") {
			return nil, errors.New("不是 Git 仓库")
		}
		return nil, fmt.Errorf("git log 失败: %s", strings.TrimSpace(stderr.String()))
	}
	commits := []Commit{}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(stdout.String(), "\r\n", "\n"), "\n") {
		parts := strings.SplitN(line, "|", 4)
		if len(parts) != 4 {
			continue
		}
		author := parts[1]
		if mapped, ok := authorMap[author]; ok && mapped != "" {
			author = mapped
		}
		key := author + "|" + parts[3]
		if seen[key] {
			continue
		}
		seen[key] = true
		commits = append(commits, Commit{Hash: parts[0], Author: author, Date: parts[2], Message: parts[3]})
	}
	return commits, nil
}

// FormatCommitsForAI 格式化为 AI 输入文本。
func FormatCommitsForAI(commits []Commit) string {
	lines := make([]string, 0, len(commits))
	for _, c := range commits {
		lines = append(lines, "["+c.Date+"] "+c.Author+" | "+c.Message)
	}
	return strings.Join(lines, "\n")
}
