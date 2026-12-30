// Package yunxiao 封装本项目用到的云效 OpenAPI（流水线、组织管理）。
package yunxiao

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TokenProvider 提供访问令牌；由 auth.Manager 实现。
type TokenProvider interface {
	AccessToken(ctx context.Context) (string, error)
	ForceRefresh(ctx context.Context) (string, error)
}

// Client 是云效 OpenAPI 的最小客户端。
type Client struct {
	BaseURL string
	Tokens  TokenProvider
	HTTP    *http.Client
}

// Organization 是云效组织。
type Organization struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Pipeline 是流水线列表项。
type Pipeline struct {
	PipelineID      int64  `json:"pipelineId"`
	PipelineName    string `json:"pipelineName"`
	CreateAccountID string `json:"createAccountId"`
	CreateTime      int64  `json:"createTime"`
}

// PipelinePage 是分页后的流水线列表（分页信息来自响应头 x-*）。
type PipelinePage struct {
	Items      []Pipeline `json:"items"`
	Page       int        `json:"page"`
	PerPage    int        `json:"perPage"`
	Total      int        `json:"total"`
	TotalPages int        `json:"totalPages"`
}

// APIError 表示云效 OpenAPI 返回的业务错误。
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	if e.Status == http.StatusUnauthorized {
		return "云效登录态无效或已过期，请重新登录"
	}
	if e.Message != "" {
		return fmt.Sprintf("云效接口返回错误 %s: %s", e.Code, e.Message)
	}
	if e.Code != "" {
		return fmt.Sprintf("云效接口返回错误 %s (HTTP %d)", e.Code, e.Status)
	}
	return fmt.Sprintf("云效接口返回错误 (HTTP %d)", e.Status)
}

func NewClient(baseURL string, tokens TokenProvider, hc *http.Client) *Client {
	if hc == nil {
		hc = &http.Client{}
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), Tokens: tokens, HTTP: hc}
}

// ListOrganizations 查询当前用户加入的组织列表。
// GET /oapi/v1/platform/organizations
func (c *Client) ListOrganizations(ctx context.Context) ([]Organization, error) {
	q := url.Values{"page": {"1"}, "perPage": {"100"}}
	body, _, err := c.get(ctx, "/oapi/v1/platform/organizations", q)
	if err != nil {
		return nil, err
	}
	var orgs []Organization
	if err := json.Unmarshal(body, &orgs); err != nil {
		return nil, fmt.Errorf("解析组织列表失败: %w", err)
	}
	if orgs == nil {
		orgs = []Organization{}
	}
	return orgs, nil
}

// ListPipelines 分页查询指定组织下的流水线（perPage 上限 30）。
// GET /oapi/v1/flow/organizations/{organizationId}/pipelines
func (c *Client) ListPipelines(ctx context.Context, orgID, keyword string, page, perPage int) (*PipelinePage, error) {
	if orgID == "" {
		return nil, fmt.Errorf("尚未选择组织")
	}
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 30 {
		perPage = 30
	}
	q := url.Values{"page": {strconv.Itoa(page)}, "perPage": {strconv.Itoa(perPage)}}
	if kw := strings.TrimSpace(keyword); kw != "" {
		q.Set("pipelineName", kw)
	}
	path := "/oapi/v1/flow/organizations/" + url.PathEscape(orgID) + "/pipelines"
	body, hdr, err := c.get(ctx, path, q)
	if err != nil {
		return nil, err
	}
	items := []Pipeline{}
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("解析流水线列表失败: %w", err)
	}
	out := &PipelinePage{
		Items:      items,
		Page:       page,
		PerPage:    perPage,
		Total:      atoi(hdr.Get("x-total")),
		TotalPages: atoi(hdr.Get("x-total-pages")),
	}
	if out.TotalPages == 0 {
		if len(items) >= perPage {
			out.TotalPages = page + 1
		} else {
			out.TotalPages = page
		}
	}
	if out.Total == 0 && len(items) > 0 && out.TotalPages <= 1 {
		out.Total = len(items)
	}
	return out, nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func (c *Client) get(ctx context.Context, path string, query url.Values) ([]byte, http.Header, error) {
	tok, err := c.Tokens.AccessToken(ctx)
	if err != nil {
		return nil, nil, err
	}
	body, hdr, status, err := c.do(ctx, path, query, tok)
	if err != nil {
		return nil, nil, err
	}
	if status == http.StatusUnauthorized {
		// 访问令牌可能已被服务端失效，强制刷新后重试一次。
		tok, err = c.Tokens.ForceRefresh(ctx)
		if err != nil {
			return nil, nil, err
		}
		body, hdr, status, err = c.do(ctx, path, query, tok)
		if err != nil {
			return nil, nil, err
		}
	}
	if status < 200 || status >= 300 {
		return nil, nil, parseAPIError(status, body)
	}
	return body, hdr, nil
}

func (c *Client) do(ctx context.Context, path string, query url.Values, token string) ([]byte, http.Header, int, error) {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	// 同时带上 OpenAPI 令牌头与 OAuth Bearer 头，兼容个人访问令牌与 OAuth 访问令牌。
	req.Header.Set("x-yunxiao-token", token)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("请求云效接口失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, nil, 0, fmt.Errorf("读取云效接口响应失败: %w", err)
	}
	return body, resp.Header, resp.StatusCode, nil
}

func parseAPIError(status int, body []byte) error {
	var eb struct {
		ErrorCode    string `json:"errorCode"`
		ErrorMessage string `json:"errorMessage"`
		Code         string `json:"code"`
		Message      string `json:"message"`
	}
	_ = json.Unmarshal(body, &eb)
	apiErr := &APIError{Status: status}
	if eb.ErrorCode != "" || eb.ErrorMessage != "" {
		apiErr.Code = eb.ErrorCode
		apiErr.Message = eb.ErrorMessage
	} else {
		apiErr.Code = eb.Code
		apiErr.Message = eb.Message
	}
	if apiErr.Code == "" && apiErr.Message == "" {
		apiErr.Message = strings.TrimSpace(string(body))
		if r := []rune(apiErr.Message); len(r) > 200 {
			apiErr.Message = string(r[:200]) + "…"
		}
	}
	return apiErr
}
