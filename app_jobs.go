package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"flowdeck/internal/appconfig"
	"flowdeck/internal/batch"
	"flowdeck/internal/store"
	"flowdeck/internal/yunxiao"
)

type ActionableJobView struct {
	Action       string          `json:"action"`
	PipelineID   int64           `json:"pipelineId"`
	RunID        int64           `json:"runId"`
	JobID        int64           `json:"jobId"`
	JobName      string          `json:"jobName"`
	StageName    string          `json:"stageName"`
	Status       string          `json:"status"`
	WaitMs       int64           `json:"waitMs"`
	Params       json.RawMessage `json:"params"`
	PipelineName string          `json:"pipelineName"`
}

func toJobView(j yunxiao.ActionableJob, name string) ActionableJobView {
	return ActionableJobView{
		Action: j.Action, PipelineID: j.PipelineID, RunID: j.RunID, JobID: j.JobID,
		JobName: j.JobName, StageName: j.StageName, Status: j.Status, WaitMs: j.WaitMs,
		Params: j.Params, PipelineName: name,
	}
}

type JobActionItem struct {
	PipelineID   int64           `json:"pipelineId"`
	RunID        int64           `json:"runId"`
	JobID        int64           `json:"jobId"`
	PipelineName string          `json:"pipelineName"`
	StageName    string          `json:"stageName"`
	JobName      string          `json:"jobName"`
	Status       string          `json:"status"`
	Action       string          `json:"action"`
	Params       json.RawMessage `json:"params"`
}

type JobActionRequest struct {
	Action  string          `json:"action"`
	Items   []JobActionItem `json:"items"`
	Comment string          `json:"comment"`
}

var jobActionNames = map[string]string{
	"retry":  "重试",
	"skip":   "跳过",
	"stop":   "终止",
	"pass":   "通过",
	"refuse": "拒绝",
}

// GetAllowSkip 返回是否已开启危险操作「允许跳过任务」。
func (a *App) GetAllowSkip() bool {
	if a.store == nil {
		return false
	}
	return a.store.Get().AllowSkip
}

// SetAllowSkip 更新「允许跳过任务」策略。
func (a *App) SetAllowSkip(allow bool) error {
	if a.store == nil {
		return errors.New("配置未加载")
	}
	return a.store.Update(func(c *appconfig.Config) { c.AllowSkip = allow })
}

func (a *App) pipelineName(org string, id int64) string {
	if r, ok, _ := a.db.GetPipeline(org, id); ok {
		return r.Name
	}
	return fmt.Sprintf("#%d", id)
}

// ListActionableJobs 返回指定运行（默认最近一次）按 actions[] 判定的可执行任务。
func (a *App) ListActionableJobs(pipelineID, runID int64) ([]ActionableJobView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 40*time.Second)
	defer cancel()
	if runID == 0 {
		runs, err := a.api.ListPipelineRuns(ctx, org, pipelineID, 1, 1)
		if err != nil {
			return nil, err
		}
		if len(runs) == 0 {
			return []ActionableJobView{}, nil
		}
		runID = runs[0].PipelineRunID
	}
	d, err := a.api.GetPipelineRun(ctx, org, pipelineID, runID)
	if err != nil {
		return nil, err
	}
	name := a.pipelineName(org, pipelineID)
	jobs := yunxiao.ActionableJobs(d)
	out := make([]ActionableJobView, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, toJobView(j, name))
	}
	return out, nil
}

func (a *App) execJobAction(ctx context.Context, org string, it JobActionItem, action, comment string) (int64, string, error) {
	cctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	var err error
	switch action {
	case "retry":
		err = a.api.RetryJob(cctx, org, it.PipelineID, it.RunID, it.JobID)
	case "skip":
		err = a.api.SkipJob(cctx, org, it.PipelineID, it.RunID, it.JobID)
	case "stop":
		err = a.api.StopJob(cctx, org, it.PipelineID, it.RunID, it.JobID)
	case "pass":
		var payload any
		if len(it.Params) > 0 {
			payload = it.Params
		}
		err = a.api.PassValidate(cctx, org, it.PipelineID, it.RunID, it.JobID, payload)
	case "refuse":
		var payload any
		if len(it.Params) > 0 {
			payload = it.Params
		}
		err = a.api.RefuseValidate(cctx, org, it.PipelineID, it.RunID, it.JobID, payload)
	default:
		return 0, "", errors.New("不支持的操作")
	}
	if err != nil {
		return 0, "", err
	}
	msg := jobActionNames[action] + "成功"
	if comment != "" {
		msg += " · " + truncate(comment, 80)
	}
	return 0, msg, nil
}

// BatchJobAction 顺序执行任务动作并持久化批次与审计。
func (a *App) BatchJobAction(req JobActionRequest) (*BatchResult, error) {
        if err := a.requireUnlocked(); err != nil { return nil, err }
        org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	name, ok := jobActionNames[req.Action]
	if !ok {
		return nil, errors.New("不支持的操作")
	}
	if req.Action == "skip" && !a.GetAllowSkip() {
		return nil, errors.New("跳过未开启")
	}
	if len(req.Items) == 0 {
		return nil, errors.New("没有可操作的任务")
	}
	if len(req.Items) > 100 {
		return nil, errors.New("单批上限 100 项")
	}
	for _, it := range req.Items {
		if it.PipelineID == 0 || it.RunID == 0 || it.JobID == 0 {
			return nil, errors.New("任务参数不完整")
		}
		if _, ok, _ := a.db.GetPipeline(org, it.PipelineID); !ok {
			return nil, errors.New("流水线不在当前组织")
		}
	}
	labels := make([]string, len(req.Items))
	for i, it := range req.Items {
		label := it.PipelineName
		if label == "" {
			label = a.pipelineName(org, it.PipelineID)
		}
		if it.JobName != "" {
			label += " / " + it.JobName
		}
		labels[i] = label
	}
	snap, _ := json.Marshal(map[string]any{"action": req.Action, "items": len(req.Items), "comment": req.Comment})
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Minute)
	defer cancel()
	batchID, items, err := batch.Run(ctx, a.db, labels, batch.Options{
		OrgID: org, Kind: "job_action", Title: fmt.Sprintf("%s %d 项", name, len(req.Items)),
		ParamsJSON: string(snap),
		Exec: func(ctx context.Context, idx int) (int64, string, error) {
			return a.execJobAction(ctx, org, req.Items[idx], req.Action, req.Comment)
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
	a.db.AddAudit("job_action", req.Action, fmt.Sprintf("batch=%s items=%d", batchID, len(items)), "done")
	return &BatchResult{BatchID: batchID, Items: items}, nil
}

// RetryLatestFailed 对每条流水线最近一次失败运行重试首个可执行任务。
func (a *App) RetryLatestFailed(pipelineIDs []int64) (*BatchResult, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if len(pipelineIDs) > 100 {
		return nil, errors.New("单批上限 100 项")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Minute)
	defer cancel()
	items := []JobActionItem{}
	for _, pid := range pipelineIDs {
		if _, ok, _ := a.db.GetPipeline(org, pid); !ok {
			continue
		}
		runs, err := a.api.ListPipelineRuns(ctx, org, pid, 1, 10)
		if err != nil {
			continue
		}
		var failedRun int64
		for _, r := range runs {
			if r.Status == "FAIL" {
				failedRun = r.PipelineRunID
				break
			}
		}
		if failedRun == 0 {
			continue
		}
		d, err := a.api.GetPipelineRun(ctx, org, pid, failedRun)
		if err != nil {
			continue
		}
		for _, j := range yunxiao.ActionableJobs(d) {
			if j.Action != "RetryPipelineJobRun" {
				continue
			}
			items = append(items, JobActionItem{
				PipelineID: pid, RunID: failedRun, JobID: j.JobID,
				PipelineName: a.pipelineName(org, pid), StageName: j.StageName,
				JobName: j.JobName, Status: j.Status, Action: "retry", Params: j.Params,
			})
			break
		}
	}
	if len(items) == 0 {
		return nil, errors.New("无可重试任务")
	}
	return a.BatchJobAction(JobActionRequest{Action: "retry", Items: items})
}

// ListWaitingValidations 聚合当前可执行的审批卡点任务（并发 4，默认上限 200 条流水线）。
func (a *App) ListWaitingValidations(limit int) ([]ActionableJobView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	list, err := a.db.ListPipelines(org)
	if err != nil {
		return nil, err
	}
	type candidate struct {
		pid  int64
		run  int64
		name string
	}
	cands := []candidate{}
	for _, p := range list {
		if p.Denied {
			continue
		}
		r, ok, _ := a.db.LatestRun(org, p.PipelineID)
		if !ok || (r.Status != "WAITING" && r.Status != "RUNNING" && r.Status != "INIT" && r.Status != "READY" && r.Status != "QUEUED" && r.Status != "PAUSE" && r.Status != "PAUSED") {
			continue
		}
		cands = append(cands, candidate{pid: p.PipelineID, run: r.RunID, name: p.Name})
		if len(cands) >= limit {
			break
		}
	}
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	out := []ActionableJobView{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, c := range cands {
		wg.Add(1)
		go func(c candidate) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			d, err := a.api.GetPipelineRun(ctx, org, c.pid, c.run)
			if err != nil {
				return
			}
			for _, j := range yunxiao.ActionableJobs(d) {
				if j.Action != "PassPipelineValidate" {
					continue
				}
				mu.Lock()
				out = append(out, toJobView(j, c.name))
				mu.Unlock()
			}
		}(c)
	}
	wg.Wait()
	return out, nil
}

// ListJobsByAction 汇总指定动作的可执行任务；pipelineIDs 为空时扫描最近 100 条本地运行。
func (a *App) ListJobsByAction(action string, pipelineIDs []int64) ([]ActionableJobView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	want, ok := map[string]string{
		"retry": "RetryPipelineJobRun", "skip": "SkipPipelineJobRun", "stop": "StopPipelineJobRun",
		"pass": "PassPipelineValidate", "refuse": "RefusePipelineValidate",
	}[action]
	if !ok {
		return nil, errors.New("不支持的操作")
	}
	ids := pipelineIDs
	if len(ids) == 0 {
		list, err := a.db.ListPipelines(org)
		if err != nil {
			return nil, err
		}
		type cand struct {
			pid   int64
			start int64
		}
		cands := []cand{}
		for _, p := range list {
			if p.Denied {
				continue
			}
			if r, ok, _ := a.db.LatestRun(org, p.PipelineID); ok {
				cands = append(cands, cand{pid: p.PipelineID, start: r.StartTime})
			}
		}
		sort.Slice(cands, func(i, j int) bool { return cands[i].start > cands[j].start })
		for i, c := range cands {
			if i >= 100 {
				break
			}
			ids = append(ids, c.pid)
		}
	}
	if len(ids) > 100 {
		ids = ids[:100]
	}
	out := []ActionableJobView{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, pid := range ids {
		wg.Add(1)
		go func(pid int64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			jobs, err := a.ListActionableJobs(pid, 0)
			if err != nil {
				return
			}
			for _, j := range jobs {
				if j.Action != want {
					continue
				}
				mu.Lock()
				out = append(out, j)
				mu.Unlock()
			}
		}(pid)
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return out[i].WaitMs > out[j].WaitMs })
	return out, nil
}
