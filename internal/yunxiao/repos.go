package yunxiao

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Repository 是代码管理 API 返回的代码库。
type Repository struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Path           string `json:"pathWithNamespace"`
	HTTPURL        string `json:"httpUrlToRepo"`
	SSHURL         string `json:"sshUrlToRepo"`
	WebURL         string `json:"webUrl"`
	DefaultBranch  string `json:"defaultBranch"`
	Visibility     string `json:"visibility"`
	AccessLevel    int    `json:"accessLevel"`
	Archived       bool   `json:"archived"`
	LastActivityAt int64  `json:"lastActivityAt"`
}

// Namespace 是代码组（命名空间）树节点。
type Namespace struct {
	ID                int64  `json:"id"`
	ParentID          int64  `json:"parentId"`
	Name              string `json:"name"`
	Path              string `json:"path"`
	FullPath          string `json:"fullPath"`
	PathWithNamespace string `json:"pathWithNamespace"`
	Kind              string `json:"kind"`
	Visibility        string `json:"visibility"`
	WebURL            string `json:"webUrl"`
}

// Ref 是分支或 Tag。
type Ref struct {
	Name   string `json:"name"`
	Commit string `json:"commit"`
}

func codeupPath(orgID string, suffix string) string {
	return "/oapi/v1/codeup/organizations/" + url.PathEscape(orgID) + suffix
}

// ListRepositories 分页拉取组织下用户可访问的代码库。
func (c *Client) ListRepositories(ctx context.Context, orgID string, page, perPage int, orderBy, sort string) ([]Repository, error) {
	if orgID == "" {
		return nil, fmt.Errorf("尚未选择组织")
	}
	q := url.Values{"page": {strconv.Itoa(page)}, "perPage": {strconv.Itoa(perPage)}}
	if orderBy != "" {
		q.Set("orderBy", orderBy)
	}
	if sort != "" {
		q.Set("sort", sort)
	}
	body, _, err := c.request(ctx, http.MethodGet, codeupPath(orgID, "/repositories"), q, nil)
	if err != nil {
		return nil, err
	}
	var out []Repository
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析代码库列表失败: %w", err)
	}
	if out == nil {
		out = []Repository{}
	}
	return out, nil
}

// ListNamespaces 分页拉取代码组树。
func (c *Client) ListNamespaces(ctx context.Context, orgID string, page, perPage int) ([]Namespace, error) {
	q := url.Values{"page": {strconv.Itoa(page)}, "perPage": {strconv.Itoa(perPage)}}
	body, _, err := c.request(ctx, http.MethodGet, codeupPath(orgID, "/namespaces"), q, nil)
	if err != nil {
		return nil, err
	}
	var out []Namespace
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析代码组列表失败: %w", err)
	}
	if out == nil {
		out = []Namespace{}
	}
	return out, nil
}

// ListGroupRepositories 分页拉取指定代码组下的代码库。
func (c *Client) ListGroupRepositories(ctx context.Context, orgID string, groupID int64, page, perPage int) ([]Repository, error) {
	q := url.Values{"page": {strconv.Itoa(page)}, "perPage": {strconv.Itoa(perPage)}}
	p := codeupPath(orgID, "/groups/"+strconv.FormatInt(groupID, 10)+"/repositories")
	body, _, err := c.request(ctx, http.MethodGet, p, q, nil)
	if err != nil {
		return nil, err
	}
	var out []Repository
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析代码组仓库失败: %w", err)
	}
	if out == nil {
		out = []Repository{}
	}
	return out, nil
}

// GetRepository 查询代码库详情。
func (c *Client) GetRepository(ctx context.Context, orgID string, repoIDOrPath string) (*Repository, error) {
	body, _, err := c.request(ctx, http.MethodGet, codeupPath(orgID, "/repositories/"+url.PathEscape(repoIDOrPath)), nil, nil)
	if err != nil {
		return nil, err
	}
	var out Repository
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析代码库详情失败: %w", err)
	}
	return &out, nil
}

// ListRefs 查询分支或 Tag；kind 取 branches / tags。
func (c *Client) ListRefs(ctx context.Context, orgID string, repoID int64, kind, keyword string, page, perPage int) ([]Ref, error) {
	if kind != "branches" && kind != "tags" {
		return nil, fmt.Errorf("不支持的引用类型 %s", kind)
	}
	q := url.Values{"page": {strconv.Itoa(page)}, "perPage": {strconv.Itoa(perPage)}}
	if kw := strings.TrimSpace(keyword); kw != "" {
		q.Set("search", kw)
	}
	p := codeupPath(orgID, "/repositories/"+strconv.FormatInt(repoID, 10)+"/"+kind)
	body, _, err := c.request(ctx, http.MethodGet, p, q, nil)
	if err != nil {
		return nil, err
	}
	var out []Ref
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析分支/Tag 失败: %w", err)
	}
	if out == nil {
		out = []Ref{}
	}
	return out, nil
}
