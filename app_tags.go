package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"flowdeck/internal/store"
	"flowdeck/internal/tagging"
	"flowdeck/internal/yunxiao"
)

type ReleasePage struct {
	Items   []store.ReleaseRecord `json:"items"`
	Page    int                   `json:"page"`
	HasMore bool                  `json:"hasMore"`
}

var tagLikeRe = regexp.MustCompile(`^[vV]?\d+(\.\d+)+.*$`)

func refTypeOf(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "unknown"
	}
	if strings.Contains(v, "/") {
		return "branch"
	}
	if tagLikeRe.MatchString(v) {
		return "tag"
	}
	if len(v) > 1 && (v[0] == 'v' || v[0] == 'V') && unicode.IsDigit(rune(v[1])) {
		return "tag"
	}
	return "branch"
}

func paramsToMap(list []yunxiao.RunParam) map[string]string {
	m := make(map[string]string, len(list))
	for _, p := range list {
		m[p.Key] = p.Value
	}
	return m
}

// combineAutoTags 合并名称规则与运行时变量规则的自动标签候选（同标签保留首个证据）。
func combineAutoTags(name string, params []yunxiao.RunParam) []tagging.Match {
	nameMatches := tagging.NameTags(name)
	seen := map[string]bool{}
	out := make([]tagging.Match, 0, len(nameMatches)+1)
	for _, m := range nameMatches {
		if !seen[m.Tag] {
			seen[m.Tag] = true
			out = append(out, m)
		}
	}
	var runtimeMatches []tagging.Match
	if len(params) > 0 {
		runtimeMatches = tagging.RuntimeVarTags(paramsToMap(params))
	}
	for _, m := range runtimeMatches {
		if !seen[m.Tag] {
			seen[m.Tag] = true
			out = append(out, m)
		}
	}
	return out
}

// updateAutoTagsFromDetail 用流水线名称 + 最近运行参数重算自动标签（不覆盖已人工取消的标签）。
func (a *App) updateAutoTagsFromDetail(org string, pipelineID int64, params []yunxiao.RunParam) {
	if a.db == nil {
		return
	}
	name := ""
	if p, ok, _ := a.db.GetPipeline(org, pipelineID); ok {
		name = p.Name
	}
	matches := combineAutoTags(name, params)
	if len(matches) == 0 {
		return
	}
	_ = a.db.ApplyAutoTags(org, pipelineID, matches)
}

func normalizeManualTag(tag string) (string, error) {
	t := strings.TrimSpace(tag)
	if t == "" {
		return "", errors.New("标签为空")
	}
	if len([]rune(t)) > 24 {
		return "", errors.New("标签过长")
	}
	if strings.ContainsAny(t, " \t\n\r") {
		return "", errors.New("标签不能包含空格")
	}
	return t, nil
}

func (a *App) ListTagSummaries() ([]store.PipelineTagSummary, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	return a.db.ListTagSummaries(org)
}

func (a *App) GetPipelineTags(pipelineID int64) ([]store.PipelineTagView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	return a.db.ListPipelineTags(org, pipelineID)
}

func (a *App) ListPipelineTagsMap(pipelineIDs []int64) (map[int64][]store.PipelineTagView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	out := make(map[int64][]store.PipelineTagView, len(pipelineIDs))
	for _, id := range pipelineIDs {
		tags, err := a.db.ListPipelineTags(org, id)
		if err != nil {
			continue
		}
		out[id] = tags
	}
	return out, nil
}

func (a *App) AddPipelineTag(pipelineID int64, tag string) error {
	org, err := a.orgID()
	if err != nil {
		return err
	}
	if err := a.withDB(); err != nil {
		return err
	}
	t, err := normalizeManualTag(tag)
	if err != nil {
		return err
	}
	if err := a.db.AddManualTag(org, pipelineID, t); err != nil {
		return err
	}
	a.db.AddAudit("tag_add", fmt.Sprintf("pipeline=%d tag=%s", pipelineID, t), "", "ok")
	return nil
}

func (a *App) RemovePipelineTag(pipelineID int64, tag string) error {
	org, err := a.orgID()
	if err != nil {
		return err
	}
	if err := a.withDB(); err != nil {
		return err
	}
	t := strings.TrimSpace(tag)
	if err := a.db.RemoveTag(org, pipelineID, t); err != nil {
		return err
	}
	a.db.AddAudit("tag_remove", fmt.Sprintf("pipeline=%d tag=%s", pipelineID, t), "", "ok")
	return nil
}

func (a *App) RestoreAutoTag(pipelineID int64, tag string) error {
	org, err := a.orgID()
	if err != nil {
		return err
	}
	if err := a.withDB(); err != nil {
		return err
	}
	t := strings.TrimSpace(tag)
	if err := a.db.RestoreAutoTag(org, pipelineID, t); err != nil {
		return err
	}
	a.db.AddAudit("tag_restore", fmt.Sprintf("pipeline=%d tag=%s", pipelineID, t), "", "ok")
	return nil
}

// RefreshAutoTags 为指定流水线应用名称自动标签；未得到 prod 且未被人工取消时，拉取最近运行参数判断 env* 变量。
func (a *App) RefreshAutoTags(pipelineIDs []int64) error {
	org, err := a.orgID()
	if err != nil {
		return err
	}
	if err := a.withDB(); err != nil {
		return err
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)
	for _, pid := range pipelineIDs {
		wg.Add(1)
		go func(pid int64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			name := ""
			if p, ok, _ := a.db.GetPipeline(org, pid); ok {
				name = p.Name
			}
			matches := tagging.NameTags(name)
			if len(matches) > 0 {
				_ = a.db.ApplyAutoTags(org, pid, matches)
			}
			// 已经存在 prod 记录（生效或人工取消）则不再请求运行参数
			if tags, err := a.db.ListPipelineTags(org, pid); err == nil {
				for _, t := range tags {
					if t.Tag == "prod" {
						return
					}
				}
			}
			ctx, cancel := context.WithTimeout(a.ctx, 25*time.Second)
			defer cancel()
			runs, err := a.api.ListPipelineRuns(ctx, org, pid, 1, 1)
			if err != nil || len(runs) == 0 {
				return
			}
			detail, err := a.api.GetPipelineRun(ctx, org, pid, runs[0].PipelineRunID)
			if err != nil {
				return
			}
			rt := tagging.RuntimeVarTags(paramsToMap(detail.GlobalParams))
			if len(rt) > 0 {
				_ = a.db.ApplyAutoTags(org, pid, rt)
			}
		}(pid)
	}
	wg.Wait()
	return nil
}

func buildReleaseFromDetail(rec store.ReleaseRecord, d *yunxiao.RunDetail) store.ReleaseRecord {
	version, commit, repo := "", "", ""
	if len(d.Sources) > 0 {
		version = strings.TrimSpace(d.Sources[0].Data.Branch)
		commit = strings.TrimSpace(d.Sources[0].Data.Commit)
		repo = strings.TrimSpace(d.Sources[0].Data.Repo)
	}
	var ciRef, ciID string
	for _, p := range d.GlobalParams {
		switch p.Key {
		case "CI_COMMIT_REF_NAME":
			ciRef = p.Value
		case "CI_COMMIT_ID", "CI_COMMIT_SHA":
			if ciID == "" {
				ciID = p.Value
			}
		}
		if strings.Contains(strings.ToUpper(p.Key), "COMMENT") && rec.Comment == "" {
			rec.Comment = p.Value
		}
	}
	if version == "" {
		version = ciRef
	}
	if commit == "" {
		commit = ciID
	}
	rec.Version = version
	rec.CommitID = commit
	rec.RepoURL = repo
	rec.RefType = refTypeOf(version)
	rec.FetchedAt = time.Now().UnixMilli()
	return rec
}

func (a *App) syncReleasesCore(org string, pipelineID int64, page int) (bool, error) {
	if page < 1 {
		page = 1
	}
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	runs, err := a.api.ListPipelineRuns(ctx, org, pipelineID, page, 30)
	if err != nil {
		return false, err
	}
	hasMore := len(runs) >= 30
	existing, _ := a.db.ReleaseRunIDs(org, pipelineID)
	for _, r := range runs {
		if r.Status != "SUCCESS" {
			continue
		}
		if existing[r.PipelineRunID] {
			continue
		}
		detail, derr := a.api.GetPipelineRun(ctx, org, pipelineID, r.PipelineRunID)
		if derr != nil {
			continue
		}
		rec := store.ReleaseRecord{PipelineID: pipelineID, RunID: r.PipelineRunID, Status: r.Status, TriggerMode: r.TriggerMode, Creator: r.Creator, StartedAt: r.StartTime, FinishedAt: r.EndTime}
		rec = buildReleaseFromDetail(rec, detail)
		_ = a.db.UpsertRelease(org, rec)
		a.updateAutoTagsFromDetail(org, pipelineID, detail.GlobalParams)
	}
	return hasMore, nil
}

// SyncReleases 拉取指定页的运行列表，只把成功运行补全为发版记录（幂等）。
func (a *App) SyncReleases(pipelineID int64, page int) (*ReleasePage, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	hasMore, err := a.syncReleasesCore(org, pipelineID, page)
	if err != nil {
		return nil, err
	}
	items, err := a.db.ListReleases(org, pipelineID, 300)
	if err != nil {
		return nil, err
	}
	return &ReleasePage{Items: items, Page: page, HasMore: hasMore}, nil
}

func (a *App) ListReleases(pipelineID int64, limit int) ([]store.ReleaseRecord, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	return a.db.ListReleases(org, pipelineID, limit)
}

// SyncProdReleases 对带 prod 标签的流水线增量同步最近一页成功发版记录。
func (a *App) SyncProdReleases() (int, error) {
	org, err := a.orgID()
	if err != nil {
		return 0, err
	}
	if err := a.withDB(); err != nil {
		return 0, err
	}
	ids, err := a.db.PipelinesWithTag(org, "prod")
	if err != nil {
		return 0, err
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0
	sem := make(chan struct{}, 3)
	for _, id := range ids {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if _, err := a.syncReleasesCore(org, id, 1); err == nil {
				mu.Lock()
				count++
				mu.Unlock()
			}
		}(id)
	}
	wg.Wait()
	a.db.AddAudit("sync_releases", "prod", fmt.Sprintf("pipelines=%d", len(ids)), fmt.Sprintf("ok=%d", count))
	return count, nil
}
