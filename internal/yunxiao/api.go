package yunxiao

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

type PipelineGroup struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Created int64  `json:"gmtCreate"`
}

type Tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type PipelineSource struct {
	Sign  string          `json:"sign"`
	Type  string          `json:"type"`
	Label string          `json:"label"`
	Name  string          `json:"name"`
	Data  json.RawMessage `json:"data"`
}

type PipelineConfig struct {
	Flow     string          `json:"flow"`
	Settings string          `json:"settings"`
	Sources  json.RawMessage `json:"sources"`
	Triggers json.RawMessage `json:"triggers"`
}

type PipelineDetail struct {
	ID             int64          `json:"id"`
	Name           string         `json:"name"`
	Creator        string         `json:"creatorAccountId"`
	CreateTime     int64          `json:"createTime"`
	GroupID        int64          `json:"groupId"`
	EnvID          int64          `json:"envId"`
	EnvName        string         `json:"envName"`
	Type           string         `json:"type"`
	TagList        []Tag          `json:"tagList"`
	PipelineConfig PipelineConfig `json:"pipelineConfig"`
}

type RunListItem struct {
	PipelineRunID int64  `json:"pipelineRunId"`
	PipelineID    int64  `json:"pipelineId"`
	Status        string `json:"status"`
	StartTime     int64  `json:"startTime"`
	EndTime       int64  `json:"endTime"`
	TriggerMode   int    `json:"triggerMode"`
	Creator       string `json:"creatorAccountId"`
}

type RunParam struct {
	Key           string `json:"key"`
	Value         string `json:"value"`
	DefaultValue  string `json:"defaultValue"`
	Description   string `json:"description"`
	Encrypted     bool   `json:"encrypted"`
	Masked        bool   `json:"masked"`
	RunningConfig bool   `json:"runningConfig"`
	Type          string `json:"type"`
	OptionType    string `json:"optionType"`
	MetaData      string `json:"metaData"`
}

type RunSource struct {
	Sign  string `json:"sign"`
	Type  string `json:"type"`
	Label string `json:"label"`
	Name  string `json:"name"`
	Data  struct {
		Branch string `json:"branch"`
		Commit string `json:"commit"`
		Repo   string `json:"repo"`
	} `json:"data"`
}

type RunDetail struct {
	PipelineRunID int64           `json:"pipelineRunId"`
	PipelineID    int64           `json:"pipelineId"`
	Status        string          `json:"status"`
	TriggerMode   int             `json:"triggerMode"`
	Creator       string          `json:"creatorAccountId"`
	CreateTime    int64           `json:"createTime"`
	UpdateTime    int64           `json:"updateTime"`
	GlobalParams  []RunParam      `json:"globalParams"`
	Sources       []RunSource     `json:"sources"`
	Stages        json.RawMessage `json:"stages"`
	Raw           json.RawMessage `json:"-"`
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, payload any, token string) ([]byte, http.Header, int, error) {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rdr io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, nil, 0, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return nil, nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("x-yunxiao-token", token)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("请求云效接口失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, nil, 0, err
	}
	return body, resp.Header, resp.StatusCode, nil
}

func (c *Client) request(ctx context.Context, method, path string, query url.Values, payload any) ([]byte, http.Header, error) {
	tok, err := c.Tokens.AccessToken(ctx)
	if err != nil {
		return nil, nil, err
	}
	body, hdr, status, err := c.doJSON(ctx, method, path, query, payload, tok)
	if err != nil {
		return nil, nil, err
	}
	if status == http.StatusUnauthorized {
		tok, err = c.Tokens.ForceRefresh(ctx)
		if err != nil {
			return nil, nil, err
		}
		body, hdr, status, err = c.doJSON(ctx, method, path, query, payload, tok)
		if err != nil {
			return nil, nil, err
		}
	}
	if status < 200 || status >= 300 {
		return nil, nil, parseAPIError(status, body)
	}
	return body, hdr, nil
}

// ListAllPipelines 分页拉取组织下全部流水线（每页 30）。
func (c *Client) ListAllPipelines(ctx context.Context, orgID string) ([]Pipeline, error) {
	out := []Pipeline{}
	perPage := 30
	path := "/oapi/v1/flow/organizations/" + url.PathEscape(orgID) + "/pipelines"
	for page := 1; page <= 200; page++ {
		body, hdr, err := c.request(ctx, http.MethodGet, path, url.Values{"page": {strconv.Itoa(page)}, "perPage": {strconv.Itoa(perPage)}}, nil)
		if err != nil {
			return out, err
		}
		var items []Pipeline
		if err := json.Unmarshal(body, &items); err != nil {
			return out, fmt.Errorf("解析流水线列表失败: %w", err)
		}
		out = append(out, items...)
		totalPages := atoi(hdr.Get("x-total-pages"))
		if len(items) < perPage || (totalPages > 0 && page >= totalPages) {
			break
		}
	}
	return out, nil
}

// ListPipelineGroups 拉取全部流水线分组。
func (c *Client) ListPipelineGroups(ctx context.Context, orgID string) ([]PipelineGroup, error) {
	out := []PipelineGroup{}
	path := "/oapi/v1/flow/organizations/" + url.PathEscape(orgID) + "/pipelineGroups"
	for page := 1; page <= 50; page++ {
		body, _, err := c.request(ctx, http.MethodGet, path, url.Values{"page": {strconv.Itoa(page)}, "perPage": {"100"}}, nil)
		if err != nil {
			return out, err
		}
		var items []PipelineGroup
		if err := json.Unmarshal(body, &items); err != nil {
			return out, fmt.Errorf("解析流水线分组失败: %w", err)
		}
		out = append(out, items...)
		if len(items) < 100 {
			break
		}
	}
	return out, nil
}

// GetPipeline 获取流水线详情。
func (c *Client) GetPipeline(ctx context.Context, orgID string, pipelineID int64) (*PipelineDetail, error) {
	path := fmt.Sprintf("/oapi/v1/flow/organizations/%s/pipelines/%d", url.PathEscape(orgID), pipelineID)
	body, _, err := c.request(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, err
	}
	var d PipelineDetail
	if err := json.Unmarshal(body, &d); err != nil {
		return nil, fmt.Errorf("解析流水线详情失败: %w", err)
	}
	return &d, nil
}

// ListPipelineRuns 获取流水线运行实例列表。
func (c *Client) ListPipelineRuns(ctx context.Context, orgID string, pipelineID int64, page, perPage int) ([]RunListItem, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 30 {
		perPage = 10
	}
	path := fmt.Sprintf("/oapi/v1/flow/organizations/%s/pipelines/%d/runs", url.PathEscape(orgID), pipelineID)
	body, _, err := c.request(ctx, http.MethodGet, path, url.Values{"page": {strconv.Itoa(page)}, "perPage": {strconv.Itoa(perPage)}}, nil)
	if err != nil {
		return nil, err
	}
	var out []RunListItem
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析运行列表失败: %w", err)
	}
	return out, nil
}

// GetPipelineRun 获取单次运行详情（含 globalParams / sources）。
func (c *Client) GetPipelineRun(ctx context.Context, orgID string, pipelineID, runID int64) (*RunDetail, error) {
	path := fmt.Sprintf("/oapi/v1/flow/organizations/%s/pipelines/%d/runs/%d", url.PathEscape(orgID), pipelineID, runID)
	body, _, err := c.request(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, err
	}
	var d RunDetail
	if err := json.Unmarshal(body, &d); err != nil {
		return nil, fmt.Errorf("解析运行详情失败: %w", err)
	}
	d.Raw = append([]byte(nil), body...)
	return &d, nil
}

// StartPipelineRun 触发一次运行，返回 pipelineRunId。
func (c *Client) StartPipelineRun(ctx context.Context, orgID string, pipelineID int64, paramsJSON string) (int64, error) {
	if paramsJSON == "" {
		paramsJSON = "{}"
	}
	path := fmt.Sprintf("/oapi/v1/flow/organizations/%s/pipelines/%d/run", url.PathEscape(orgID), pipelineID)
	body, _, err := c.request(ctx, http.MethodPost, path, nil, map[string]string{"params": paramsJSON})
	if err != nil {
		return 0, err
	}
	var out struct {
		Success       bool   `json:"success"`
		ErrorCode     string `json:"errorCode"`
		ErrorMessage  string `json:"errorMessage"`
		PipelineRunID int64  `json:"pipelineRunId"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return 0, fmt.Errorf("解析运行响应失败: %w", err)
	}
	if out.Success == false && (out.ErrorCode != "" || out.ErrorMessage != "") {
		return 0, &APIError{Status: 200, Code: out.ErrorCode, Message: out.ErrorMessage}
	}
	if out.PipelineRunID == 0 {
		return 0, fmt.Errorf("云效未返回 pipelineRunId")
	}
	return out.PipelineRunID, nil
}

// UpdatePipelineRunStop 终止一次运行（PUT /runs/{pipelineRunId}）。
func (c *Client) UpdatePipelineRunStop(ctx context.Context, orgID string, pipelineID, runID int64) error {
	path := fmt.Sprintf("/oapi/v1/flow/organizations/%s/pipelines/%d/runs/%d", url.PathEscape(orgID), pipelineID, runID)
	_, _, err := c.request(ctx, http.MethodPut, path, nil, nil)
	return err
}
