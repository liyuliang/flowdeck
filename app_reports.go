package main

import (
	"fmt"
	"strconv"
	"time"

	"flowdeck/internal/report"
)

type ExportReportRequest struct {
	Type   string `json:"type"`
	Format string `json:"format"`
	Path   string `json:"path"`
}

type ExportResult struct {
	Path string `json:"path"`
	Rows int    `json:"rows"`
}

func fmtExportTime(v int64) string {
	if v <= 0 {
		return ""
	}
	t := time.UnixMilli(v)
	if v < 1e11 {
		t = time.Unix(v, 0)
	}
	return t.Format("2006-01-02 15:04:05")
}

// ExportReport 从本地缓存导出运行 / 批次 / 审计 CSV。
func (a *App) ExportReport(req ExportReportRequest) (*ExportResult, error) {
        if err := a.requireUnlocked(); err != nil { return nil, err }
        if err := a.withDB(); err != nil {
		return nil, err
	}
	if req.Format != "" && req.Format != "csv" {
		return nil, fmt.Errorf("仅支持 CSV 格式")
	}
	var header []string
	var rows [][]string
	switch req.Type {
	case "runs":
		org, err := a.orgID()
		if err != nil {
			return nil, err
		}
		list, err := a.db.ListRuns(org, 0, 5000)
		if err != nil {
			return nil, err
		}
		names := map[int64]string{}
		pipes, _ := a.db.ListPipelines(org)
		for _, p := range pipes {
			names[p.PipelineID] = p.Name
		}
		header = []string{"流水线", "流水线ID", "运行ID", "状态", "开始时间", "结束时间", "分支", "提交", "触发", "创建人"}
		for _, r := range list {
			rows = append(rows, []string{
				names[r.PipelineID], strconv.FormatInt(r.PipelineID, 10), strconv.FormatInt(r.RunID, 10),
				r.Status, fmtExportTime(r.StartTime), fmtExportTime(r.EndTime),
				r.Branch, r.CommitID, strconv.Itoa(r.Trigger), r.Creator,
			})
		}
	case "batches":
		list, err := a.db.ListBatches(500)
		if err != nil {
			return nil, err
		}
		header = []string{"批次ID", "类型", "标题", "状态", "条目数", "创建时间", "完成时间"}
		for _, b := range list {
			rows = append(rows, []string{
				b.ID, b.Kind, b.Title, b.Status, strconv.Itoa(len(b.Items)),
				fmtExportTime(b.CreatedAt), fmtExportTime(b.FinishedAt),
			})
		}
	case "audit":
		list, err := a.db.ListAudit(2000)
		if err != nil {
			return nil, err
		}
		header = []string{"时间", "动作", "目标", "详情", "结果"}
		for _, l := range list {
			rows = append(rows, []string{fmtExportTime(l.Time), l.Action, l.Target, l.Detail, l.Result})
		}
	default:
		return nil, fmt.Errorf("不支持的报表类型")
	}
	n, err := report.WriteCSV(req.Path, header, rows)
	if err != nil {
		return nil, err
	}
	a.db.AddAudit("export_report", req.Type, req.Path, "ok")
	return &ExportResult{Path: req.Path, Rows: n}, nil
}
