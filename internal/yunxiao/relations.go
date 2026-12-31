package yunxiao

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// RelationAPI 是流水线关联接口的原始条目，字段名以实际返回为准。
type RelationAPI struct {
	Type       string `json:"type"`
	SourceType string `json:"sourceType"`
	SourceID   string `json:"sourceId"`
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
	Raw        map[string]json.RawMessage `json:"-"`
}

// DerivedEdge 是从流水线配置推导出的调用关系边。
type DerivedEdge struct {
	ToPipelineID int64  `json:"toPipelineId"`
	RelationType string `json:"relationType"`
	Confidence   string `json:"confidence"`
	Evidence     string `json:"evidence"`
}

// RepoRef 是流水线配置中引用的代码库线索。
type RepoRef struct {
	Key                  string `json:"key"`
	Sign                 string `json:"sign"`
	DefaultBranch        string `json:"defaultBranch"`
	ServiceConnectionID  string `json:"serviceConnectionId"`
	RelationType         string `json:"relationType"`
}

var (
	rePipelineID  = regexp.MustCompile(`(?:pipelineId|pipeline_id)["']?\s*[:=]\s*["']?(\d{3,})`)
	rePipelineURL = regexp.MustCompile(`/pipelines/(\d{3,})`)
	reFlowArt     = regexp.MustCompile(`flow://(\d{3,})`)
)

// ListPipelineRelations 查询云效流水线关联接口；路径以联调为准，失败时由调用方降级。
func (c *Client) ListPipelineRelations(ctx context.Context, orgID string, pipelineID int64) ([]RelationAPI, error) {
	p := "/oapi/v1/flow/organizations/" + url.PathEscape(orgID) + "/pipelines/" + strconv.FormatInt(pipelineID, 10) + "/relations"
	body, _, err := c.request(ctx, http.MethodGet, p, url.Values{}, nil)
	if err != nil {
		return nil, err
	}
	var out []RelationAPI
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析流水线关联失败: %w", err)
	}
	return out, nil
}

// ExtractDerivedEdges 从流水线配置（YAML / 代码源 / 触发源）推导下游流水线与仓库引用。
func ExtractDerivedEdges(detail *PipelineDetail) ([]DerivedEdge, []RepoRef) {
	if detail == nil {
		return nil, nil
	}
	edges := []DerivedEdge{}
	seen := map[int64]bool{}
	add := func(id int64, kind, evidence string) {
		if id <= 0 || id == detail.ID || seen[id] {
			return
		}
		seen[id] = true
		edges = append(edges, DerivedEdge{ToPipelineID: id, RelationType: kind, Confidence: "medium", Evidence: evidence})
	}
	scanText := func(text, kind string) {
		for _, m := range rePipelineID.FindAllStringSubmatch(text, -1) {
			if id, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				add(id, kind, "config")
			}
		}
		for _, m := range rePipelineURL.FindAllStringSubmatch(text, -1) {
			if id, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				add(id, kind, "config")
			}
		}
		for _, m := range reFlowArt.FindAllStringSubmatch(text, -1) {
			if id, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				add(id, "artifact", "flow_source")
			}
		}
	}
	scanText(detail.PipelineConfig.Flow, "trigger")
	scanText(detail.PipelineConfig.Settings, "artifact")

	repos := []RepoRef{}
	seenRepo := map[string]bool{}
	addRepo := func(r RepoRef) {
		if r.Key == "" || seenRepo[r.Key] {
			return
		}
		seenRepo[r.Key] = true
		repos = append(repos, r)
	}
	var sources []struct {
		Sign string `json:"sign"`
		Type string `json:"type"`
		Data struct {
			Repo                string `json:"repo"`
			Branch              string `json:"branch"`
			ServiceConnectionID string `json:"serviceConnectionId"`
		} `json:"data"`
	}
	if json.Unmarshal(detail.PipelineConfig.Sources, &sources) == nil {
		for _, s := range sources {
			if s.Data.Repo == "" {
				continue
			}
			addRepo(RepoRef{Key: s.Data.Repo, Sign: s.Sign, DefaultBranch: s.Data.Branch, ServiceConnectionID: s.Data.ServiceConnectionID, RelationType: "source"})
		}
	}
	var triggers []struct {
		CodeSource struct {
			Point string `json:"point"`
		} `json:"codeSource"`
	}
	if json.Unmarshal(detail.PipelineConfig.Triggers, &triggers) == nil {
		for _, t := range triggers {
			if t.CodeSource.Point != "" {
				addRepo(RepoRef{Key: t.CodeSource.Point, RelationType: "trigger"})
			}
		}
	}
	// flow 制品源地址可能出现在 settings 中，形如 flow://<id> 或 artifactId。
	for _, line := range strings.Split(detail.PipelineConfig.Settings, "\n") {
		if strings.Contains(strings.ToLower(line), "flow") || strings.Contains(strings.ToLower(line), "artifact") {
			scanText(line, "artifact")
		}
	}
	return edges, repos
}
