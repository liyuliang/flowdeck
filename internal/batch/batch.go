// Package batch 顺序执行批量任务并持久化批次与逐项结果。
package batch

import (
	"context"
	"errors"
	"fmt"
	"time"

	"flowdeck/internal/store"
)

var ErrAborted = errors.New("已中止")

type UpdateFn func(item store.BatchItem)

type Options struct {
	OrgID       string
	Kind        string
	Title       string
	ParamsJSON  string
	DelayMs     int
	StopOnError bool
	Exec        func(ctx context.Context, idx int) (runID int64, message string, err error)
	OnUpdate    UpdateFn
}

func newID() string { return fmt.Sprintf("B-%d", time.Now().UnixMilli()) }

// Run 顺序执行 len(labels) 个任务项并写入本地库；ctx 取消时标记中止并跳过剩余项。
func Run(ctx context.Context, st *store.Store, labels []string, opts Options) (string, []store.BatchItem, error) {
	id := newID()
	now := time.Now().UnixMilli()
	_ = st.CreateBatch(store.BatchRecord{ID: id, OrgID: opts.OrgID, Kind: opts.Kind, Title: opts.Title, ParamsJSON: opts.ParamsJSON, Status: "running", CreatedAt: now})
	items := make([]store.BatchItem, len(labels))
	aborted := false
	for i, label := range labels {
		it := store.BatchItem{BatchID: id, Idx: i, Label: label, Target: label, Status: "pending"}
		if aborted || ctx.Err() != nil {
			it.Status = "skipped"
			it.Message = "已中止"
			items[i] = it
			_ = st.SaveBatchItem(it)
			if opts.OnUpdate != nil {
				opts.OnUpdate(it)
			}
			continue
		}
		it.Status = "running"
		it.Started = time.Now().UnixMilli()
		items[i] = it
		_ = st.SaveBatchItem(it)
		if opts.OnUpdate != nil {
			opts.OnUpdate(it)
		}
		runID, msg, err := opts.Exec(ctx, i)
		it.Finished = time.Now().UnixMilli()
		if err != nil {
			it.Status = "failed"
			it.Message = err.Error()
			items[i] = it
			_ = st.SaveBatchItem(it)
			if opts.OnUpdate != nil {
				opts.OnUpdate(it)
			}
			if opts.StopOnError {
				aborted = true
			}
		} else {
			it.Status = "success"
			it.RunID = runID
			it.ResultID = runID
			it.Message = msg
			items[i] = it
			_ = st.SaveBatchItem(it)
			if opts.OnUpdate != nil {
				opts.OnUpdate(it)
			}
		}
		if i < len(labels)-1 && opts.DelayMs > 0 && !aborted {
			select {
			case <-ctx.Done():
				aborted = true
			case <-time.After(time.Duration(opts.DelayMs) * time.Millisecond):
			}
		}
	}
	status := "done"
	if aborted && ctx.Err() == nil {
		status = "partial"
	}
	if ctx.Err() != nil {
		status = "aborted"
	}
	_ = st.UpdateBatch(id, status, time.Now().UnixMilli())
	return id, items, nil
}
