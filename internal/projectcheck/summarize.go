package projectcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const DefaultSystemPrompt = `你是一个软件项目周报生成助手。你的任务是将 Git 提交记录归纳为功能粒度的可读总结。

规则：
1. 按开发者分组，每人一个章节，章节标题格式为"## 开发者姓名 — 工作方向关键词"
2. 同一功能的多个提交必须合并为一条描述，不要逐条罗列
3. 分为四类：新功能、修复、重构、其他
4. 格式要求：
   - 新功能："做了一个 **XXX** 功能"，附带简要说明具体内容
   - 修复："修复了 **XXX** 问题"
   - 重构："重构了 **XXX**"
5. 过滤掉以下无实质内容的提交：
   - 纯合并提交（含 "Merge" 字样）
   - 冲突解决（"fix: conflict"）
   - Revert 提交
6. 对于关联的系列提交（如 DS-01 到 DS-08），合并为一条完整的功能描述
7. 输出纯 Markdown 格式，不要输出代码块包裹
8. 不要输出报告标题和元信息（周期、生成时间），只输出按开发者分组的内容`

const DefaultUserPrompt = "以下是 %s 项目从 %s 到 %s 的 Git 提交记录，请按规则归纳总结：\n\n%s"

// Summarize 调用配置的 AI 服务生成功能粒度总结；失败时返回错误，由上层降级。
func Summarize(ctx context.Context, cfg AIConfig, apiKey, projectName, since, until, commitText string) (string, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(apiKey) == "" {
		return "", errors.New("AI BaseURL 或 API Key 未配置")
	}
	sysPrompt := cfg.SystemPrompt
	if strings.TrimSpace(sysPrompt) == "" {
		sysPrompt = DefaultSystemPrompt
	}
	userPrompt := fmt.Sprintf(DefaultUserPrompt, projectName, since, until, commitText)
	if strings.TrimSpace(cfg.UserPromptTemplate) != "" {
		userPrompt = fmt.Sprintf(cfg.UserPromptTemplate, projectName, since, until, commitText)
	}
	base := strings.TrimSuffix(strings.TrimRight(cfg.BaseURL, "/"), "/v1")
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" || provider == "anthropic" {
		return summarizeAnthropic(ctx, cfg, apiKey, base, sysPrompt, userPrompt)
	}
	return summarizeOpenAI(ctx, cfg, apiKey, base, sysPrompt, userPrompt)
}

func postJSON(ctx context.Context, url string, headers map[string]string, payload any) ([]byte, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	hc := &http.Client{Timeout: 300 * time.Second}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("AI 接口 %d: %s", resp.StatusCode, strings.TrimSpace(string(body[:clipLen(len(body), 300)])))
	}
	return body, nil
}

func clipLen(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func summarizeAnthropic(ctx context.Context, cfg AIConfig, apiKey, base, sysPrompt, userPrompt string) (string, error) {
	body, err := postJSON(ctx, base+"/v1/messages", map[string]string{
		"x-api-key": apiKey, "anthropic-version": "2023-06-01",
	}, map[string]any{
		"model": cfg.Model, "max_tokens": cfg.MaxTokens, "system": sysPrompt,
		"messages": []map[string]string{{"role": "user", "content": userPrompt}},
	})
	if err != nil {
		return "", err
	}
	var out struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("解析 AI 响应失败: %w", err)
	}
	for _, c := range out.Content {
		if c.Type == "text" && strings.TrimSpace(c.Text) != "" {
			return strings.TrimSpace(c.Text), nil
		}
	}
	return "", errors.New("AI 响应为空")
}

func summarizeOpenAI(ctx context.Context, cfg AIConfig, apiKey, base, sysPrompt, userPrompt string) (string, error) {
	msg := []map[string]string{
		{"role": "system", "content": sysPrompt},
		{"role": "user", "content": userPrompt},
	}
	payload := map[string]any{"model": cfg.Model, "max_tokens": cfg.MaxTokens, "messages": msg}
	if cfg.Temperature > 0 {
		payload["temperature"] = cfg.Temperature
	}
	body, err := postJSON(ctx, base+"/v1/chat/completions", map[string]string{
		"Authorization": "Bearer " + apiKey,
	}, payload)
	if err != nil {
		return "", err
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("解析 AI 响应失败: %w", err)
	}
	if len(out.Choices) > 0 && strings.TrimSpace(out.Choices[0].Message.Content) != "" {
		return strings.TrimSpace(out.Choices[0].Message.Content), nil
	}
	return "", errors.New("AI 响应为空")
}

// SummarizeWithRetry 重试 3 次，间隔 5 秒。
func SummarizeWithRetry(ctx context.Context, cfg AIConfig, apiKey, projectName, since, until, commitText string) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		text, err := Summarize(ctx, cfg, apiKey, projectName, since, until, commitText)
		if err == nil {
			return text, nil
		}
		lastErr = err
		if attempt == 3 {
			break
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
	return "", lastErr
}
