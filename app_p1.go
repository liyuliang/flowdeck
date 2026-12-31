package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"flowdeck/internal/batch"
	"flowdeck/internal/runconfig"
	"flowdeck/internal/search"
	"flowdeck/internal/store"
	"flowdeck/internal/tagging"
	"flowdeck/internal/yunxiao"
)

type SyncResult struct {
	Pipelines int    `json:"pipelines"`
	Groups    int    `json:"groups"`
	SyncedAt  int64  `json:"syncedAt"`
	Message   string `json:"message,omitempty"`
}

type PipelineFilter struct {
	Keyword       string `json:"keyword"`
	Group         string `json:"group"`
	Mode          string `json:"mode"`
	FullText      bool   `json:"fullText"`
	CaseSensitive bool   `json:"caseSensitive"`
}

type PipelineSearchResult struct {
	Items  []store.PipelineRecord `json:"items"`
	Ranges map[int][]search.Range `json:"ranges"`
	Count  int                    `json:"count"`
}

type PipelineGroupView struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type SourceView struct {
	Sign   string `json:"sign"`
	Type   string `json:"type"`
	Label  string `json:"label"`
	Repo   string `json:"repo"`
	Branch string `json:"branch"`
}

type PipelineDetailView struct {
	PipelineID int64                `json:"pipelineId"`
	Name       string               `json:"name"`
	GroupID    int64                `json:"groupId"`
	EnvName    string               `json:"envName"`
	Type       string               `json:"type"`
	Tags       []string             `json:"tags"`
	Params     []runconfig.ParamDef `json:"params"`
	Sources    []SourceView         `json:"sources"`
	Denied     bool                 `json:"denied"`
}

type RunParamsView struct {
	HasRun bool               `json:"hasRun"`
	Run    store.RunRecord    `json:"run"`
	Params []yunxiao.RunParam `json:"params"`
	Branch string             `json:"branch"`
	Commit string             `json:"commit"`
}

type BatchRunItem struct {
	Label string                  `json:"label"`
	Inv   runconfig.RunInvocation `json:"inv"`
}

type BatchRunRequest struct {
	PipelineID  int64          `json:"pipelineId"`
	Items       []BatchRunItem `json:"items"`
	DelayMs     int            `json:"delayMs"`
	StopOnError bool           `json:"stopOnError"`
	Title       string         `json:"title"`
}

type BatchResult struct {
	BatchID string            `json:"batchId"`
	Items   []store.BatchItem `json:"items"`
}

type StopRunItem struct {
	PipelineID int64 `json:"pipelineId"`
	RunID      int64 `json:"runId"`
}

func (a *App) orgID() (string, error) {
	if a.store == nil {
		return "", errors.New("配置未加载")
	}
	org := a.store.Get().OrgID
	if org == "" {
		return "", errors.New("请先选择组织")
	}
	return org, nil
}

func (a *App) withDB() error {
	if a.db == nil {
		return errors.New("本地数据库不可用")
	}
	return nil
}

func apiErrCode(err error) string {
	var ae *yunxiao.APIError
	if errors.As(err, &ae) {
		return ae.Code
	}
	return ""
}

// SyncAll 同步流水线分组与全部流水线到本地缓存。
func (a *App) SyncAll() (*SyncResult, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 3*time.Minute)
	defer cancel()

	res := &SyncResult{}
	groups, gerr := a.api.ListPipelineGroups(ctx, org)
	groupNames := map[int64]string{}
	if gerr == nil {
		gs := make([]struct {
			ID      int64
			Name    string
			Created int64
		}, 0, len(groups))
		for _, g := range groups {
			groupNames[g.ID] = g.Name
			gs = append(gs, struct {
				ID      int64
				Name    string
				Created int64
			}{g.ID, g.Name, g.Created})
		}
		_ = a.db.UpsertGroups(org, gs)
		res.Groups = len(groups)
	} else {
		res.Message = "分组获取失败: " + errText(gerr)
	}

	list, err := a.api.ListAllPipelines(ctx, org)
	if err != nil {
		return nil, err
	}
	recs := make([]store.PipelineRecord, 0, len(list))
	for _, p := range list {
		recs = append(recs, store.PipelineRecord{PipelineID: p.PipelineID, Name: p.PipelineName, Creator: p.CreateAccountID, CreateTime: p.CreateTime})
	}
	if err := a.db.UpsertPipelines(org, recs); err != nil {
		return nil, err
	}
	for _, rec := range recs {
		if m := tagging.NameTags(rec.Name); len(m) > 0 {
			_ = a.db.ApplyAutoTags(org, rec.PipelineID, m)
		}
	}
	res.Pipelines = len(recs)
	res.SyncedAt = time.Now().UnixMilli()
	a.db.AddAudit("sync", "pipelines", fmt.Sprintf("pipelines=%d groups=%d", res.Pipelines, res.Groups), "ok")
	return res, nil
}

func (a *App) pipelineSearchCore(filter PipelineFilter) ([]store.PipelineRecord, map[int][]search.Range, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, nil, err
	}
	list, err := a.db.ListPipelines(org)
	if err != nil {
		return nil, nil, err
	}
	base := make([]store.PipelineRecord, 0, len(list))
	for _, p := range list {
		if filter.Group != "" && p.GroupName != filter.Group {
			continue
		}
		base = append(base, p)
	}
	m := search.Matcher{Mode: filter.Mode, Pattern: filter.Keyword, FullText: filter.FullText, CaseSensitive: filter.CaseSensitive}
	return search.Filter(base, m,
		func(p store.PipelineRecord) string { return p.Name },
		func(p store.PipelineRecord) []string {
			return []string{strconv.FormatInt(p.PipelineID, 10), p.Creator, p.GroupName, p.EnvName, strings.Join(p.Tags, " ")}
		})
}

// ListCachedPipelines 从本地缓存查询流水线（支持模糊 / 正则与云效分组过滤）。
func (a *App) ListCachedPipelines(filter PipelineFilter) ([]store.PipelineRecord, error) {
	out, _, err := a.pipelineSearchCore(filter)
	return out, err
}

// SearchPipelines 返回命中列表与高亮区间（rune 索引，按输出位置）。
func (a *App) SearchPipelines(filter PipelineFilter) (*PipelineSearchResult, error) {
	items, ranges, err := a.pipelineSearchCore(filter)
	if err != nil {
		return nil, err
	}
	if ranges == nil {
		ranges = map[int][]search.Range{}
	}
	return &PipelineSearchResult{Items: items, Ranges: ranges, Count: len(items)}, nil
}

// ListPipelineGroupsCached 返回已缓存的分组及数量。
func (a *App) ListPipelineGroupsCached() ([]PipelineGroupView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	list, err := a.db.ListPipelines(org)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, p := range list {
		if p.GroupName != "" {
			counts[p.GroupName]++
		}
	}
	out := []PipelineGroupView{}
	for name, n := range counts {
		out = append(out, PipelineGroupView{Name: name, Count: n})
	}
	return out, nil
}

func toTagsJSON(tags []yunxiao.Tag) string {
	arr := make([]string, 0, len(tags))
	for _, t := range tags {
		if t.Name != "" {
			arr = append(arr, t.Name)
		}
	}
	b, _ := json.Marshal(arr)
	return string(b)
}

func parseSources(raw json.RawMessage, defaultBranch string) []SourceView {
	var list []yunxiao.PipelineSource
	_ = json.Unmarshal(raw, &list)
	out := make([]SourceView, 0, len(list))
	for _, s := range list {
		var d struct {
			Repo   string `json:"repo"`
			Branch string `json:"branch"`
		}
		_ = json.Unmarshal(s.Data, &d)
		branch := d.Branch
		if branch == "" {
			branch = defaultBranch
		}
		out = append(out, SourceView{Sign: s.Sign, Type: s.Type, Label: s.Label, Repo: d.Repo, Branch: branch})
	}
	return out
}

// GetPipelineDetail 获取流水线详情（运行参数定义 / 代码源）；无权限时缓存 denied。
func (a *App) GetPipelineDetail(pipelineID int64) (*PipelineDetailView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	d, err := a.api.GetPipeline(ctx, org, pipelineID)
	if err != nil {
		if apiErrCode(err) == "InvalidPipeline.NotHavePipelinePermission" {
			_ = a.db.MarkDenied(org, pipelineID)
			return nil, errors.New("无权限查看该流水线")
		}
		return nil, err
	}
	settingsRaw := d.PipelineConfig.Settings
	defs := runconfig.ParseSettings(settingsRaw)
	running := runconfig.RunningParams(defs)
	srcs := parseSources(d.PipelineConfig.Sources, "")
	tagsJSON := toTagsJSON(d.TagList)
	groupName := ""
	if d.GroupID != 0 {
		if r, ok, _ := a.db.GetPipeline(org, pipelineID); ok {
			groupName = r.GroupName
		}
	}
	_ = a.db.UpdatePipelineMeta(org, pipelineID, d.GroupID, groupName, d.EnvID, d.EnvName, d.Type, tagsJSON)
	_ = a.db.SaveDetail(org, pipelineID, "", settingsRaw, false)

	tags := []string{}
	_ = json.Unmarshal([]byte(tagsJSON), &tags)
	return &PipelineDetailView{PipelineID: pipelineID, Name: d.Name, GroupID: d.GroupID, EnvName: d.EnvName, Type: d.Type, Tags: tags, Params: running, Sources: srcs}, nil
}

// GetLatestRun 获取流水线最近一次运行及运行参数（refresh=true 时实时拉取）。
func (a *App) GetLatestRun(pipelineID int64, refresh bool) (*RunParamsView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 40*time.Second)
	defer cancel()
	out := &RunParamsView{Params: []yunxiao.RunParam{}}
	if refresh {
		runs, err := a.api.ListPipelineRuns(ctx, org, pipelineID, 1, 1)
		if err != nil {
			return nil, err
		}
		if len(runs) == 0 {
			return out, nil
		}
		r := runs[0]
		rec := store.RunRecord{PipelineID: pipelineID, RunID: r.PipelineRunID, Status: r.Status, StartTime: r.StartTime, EndTime: r.EndTime, Trigger: r.TriggerMode, Creator: r.Creator}
		_ = a.db.UpsertRuns(org, []store.RunRecord{rec})
		detail, derr := a.api.GetPipelineRun(ctx, org, pipelineID, r.PipelineRunID)
		if derr != nil {
			out.HasRun = true
			out.Run = rec
			return out, nil
		}
		out.HasRun = true
		out.Params = detail.GlobalParams
		if len(detail.Sources) > 0 {
			out.Branch = detail.Sources[0].Data.Branch
			out.Commit = detail.Sources[0].Data.Commit
		}
		if out.Branch == "" {
			for _, p := range detail.GlobalParams {
				if p.Key == "CI_COMMIT_REF_NAME" && p.Value != "" {
					out.Branch = p.Value
				}
			}
		}
		rec.Branch = out.Branch
		rec.CommitID = out.Commit
		out.Run = rec
		_ = a.db.UpsertRuns(org, []store.RunRecord{rec})
		a.updateAutoTagsFromDetail(org, pipelineID, detail.GlobalParams)
		return out, nil
	}
	rec, ok, err := a.db.LatestRun(org, pipelineID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return out, nil
	}
	out.HasRun = true
	out.Run = rec
	out.Branch = rec.Branch
	out.Commit = rec.CommitID
	return out, nil
}

// RefreshLatestRuns 批量刷新指定流水线的最新运行（并发 4），返回成功的记录。
func (a *App) RefreshLatestRuns(pipelineIDs []int64) (map[int64]store.RunRecord, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 90*time.Second)
	defer cancel()
	out := map[int64]store.RunRecord{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, pid := range pipelineIDs {
		wg.Add(1)
		go func(pid int64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			runs, err := a.api.ListPipelineRuns(ctx, org, pid, 1, 1)
			if err != nil || len(runs) == 0 {
				return
			}
			r := runs[0]
			rec := store.RunRecord{PipelineID: pid, RunID: r.PipelineRunID, Status: r.Status, StartTime: r.StartTime, EndTime: r.EndTime, Trigger: r.TriggerMode, Creator: r.Creator}
			_ = a.db.UpsertRuns(org, []store.RunRecord{rec})
			mu.Lock()
			out[pid] = rec
			mu.Unlock()
		}(pid)
	}
	wg.Wait()
	return out, nil
}

// RunPipeline 触发单条流水线一次运行。
func (a *App) RunPipeline(pipelineID int64, inv runconfig.RunInvocation) (int64, error) {
        if err := a.requireUnlocked(); err != nil { return 0, err }
        org, err := a.orgID()
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 40*time.Second)
	defer cancel()
	pj, _ := inv.JSON()
	runID, err := a.api.StartPipelineRun(ctx, org, pipelineID, pj)
	if a.db != nil {
		res := "ok"
		if err != nil {
			res = err.Error()
		}
		a.db.AddAudit("run", fmt.Sprintf("pipeline=%d", pipelineID), truncate(pj, 300), res)
	}
	return runID, err
}

// BatchRun 按组合顺序触发批量运行并持久化批次结果。
func (a *App) BatchRun(req BatchRunRequest) (*BatchResult, error) {
        if err := a.requireUnlocked(); err != nil { return nil, err }
        org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	if len(req.Items) == 0 {
		return nil, errors.New("没有可运行的组合")
	}
	if len(req.Items) > 500 {
		return nil, errors.New("超过上限 500")
	}
	title := req.Title
	if title == "" {
		title = fmt.Sprintf("批量运行 · %d 项", len(req.Items))
	}
	labels := make([]string, len(req.Items))
	for i, it := range req.Items {
		labels[i] = it.Label
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Minute)
	defer cancel()
	paramsSnap, _ := json.Marshal(map[string]any{"pipelineId": req.PipelineID, "items": len(req.Items), "delayMs": req.DelayMs, "stopOnError": req.StopOnError})
	batchID, items, err := batch.Run(ctx, a.db, labels, batch.Options{
		OrgID: org, Kind: "run_matrix", Title: title, ParamsJSON: string(paramsSnap),
		DelayMs: req.DelayMs, StopOnError: req.StopOnError,
		Exec: func(ctx context.Context, idx int) (int64, string, error) {
			inv := req.Items[idx].Inv
			if inv.Comment == "" {
				inv.Comment = truncate(labels[idx], 200)
			}
			pj, _ := inv.JSON()
			cctx, ccancel := context.WithTimeout(ctx, 40*time.Second)
			defer ccancel()
			runID, err := a.api.StartPipelineRun(cctx, org, req.PipelineID, pj)
			if err != nil {
				return 0, "", err
			}
			return runID, fmt.Sprintf("已触发 #%d", runID), nil
		},
		OnUpdate: func(it store.BatchItem) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "batch:update", it)
			}
		},
	})
	if err != nil {
		return nil, err
	}
	resStr := fmt.Sprintf("batch=%s items=%d", batchID, len(items))
	a.db.AddAudit("batch_run", fmt.Sprintf("pipeline=%d", req.PipelineID), resStr, "done")
	return &BatchResult{BatchID: batchID, Items: items}, nil
}

// StopRun 终止单次运行。
func (a *App) StopRun(pipelineID, runID int64) error {
        if err := a.requireUnlocked(); err != nil { return err }
        org, err := a.orgID()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	err = a.api.UpdatePipelineRunStop(ctx, org, pipelineID, runID)
	if a.db != nil {
		res := "ok"
		if err != nil {
			res = err.Error()
		}
		a.db.AddAudit("stop", fmt.Sprintf("pipeline=%d run=%d", pipelineID, runID), "", res)
	}
	return err
}

// StopRuns 批量终止；返回逐项结果（不抛错，便于展示）。
func (a *App) StopRuns(items []StopRunItem) []store.BatchItem {
	out := make([]store.BatchItem, 0, len(items))
	for _, it := range items {
		rec := store.BatchItem{Target: fmt.Sprintf("%d/%d", it.PipelineID, it.RunID), Label: fmt.Sprintf("#%d", it.RunID), Status: "success", Message: "已终止", RunID: it.RunID}
		if err := a.StopRun(it.PipelineID, it.RunID); err != nil {
			rec.Status = "failed"
			rec.Message = err.Error()
		}
		out = append(out, rec)
	}
	return out
}

// ListRuns 返回指定流水线的运行记录（refresh=true 时实时拉取最近 20 条）。
func (a *App) ListRuns(pipelineID int64, refresh bool) ([]store.RunRecord, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	if refresh {
		ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
		defer cancel()
		runs, err := a.api.ListPipelineRuns(ctx, org, pipelineID, 1, 20)
		if err != nil {
			return nil, err
		}
		recs := make([]store.RunRecord, 0, len(runs))
		for _, r := range runs {
			recs = append(recs, store.RunRecord{PipelineID: pipelineID, RunID: r.PipelineRunID, Status: r.Status, StartTime: r.StartTime, EndTime: r.EndTime, Trigger: r.TriggerMode, Creator: r.Creator})
		}
		_ = a.db.UpsertRuns(org, recs)
	}
	return a.db.ListRuns(org, pipelineID, 20)
}

// ListBatches 返回最近批次（含逐项结果）。
func (a *App) ListBatches(limit int) ([]store.BatchWithItems, error) {
	if err := a.withDB(); err != nil {
		return nil, err
	}
	return a.db.ListBatches(limit)
}

// ListAudit 返回最近操作审计记录。
func (a *App) ListAudit(limit int) ([]store.AuditLog, error) {
	if err := a.withDB(); err != nil {
		return nil, err
	}
	return a.db.ListAudit(limit)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

var _ = http.MethodGet
