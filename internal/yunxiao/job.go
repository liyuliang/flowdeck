package yunxiao

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// JobAction 表示任务上可执行的一个动作；disable=false 才代表当前用户可执行。
type JobAction struct {
	Type    string          `json:"type"`
	Disable bool            `json:"disable"`
	Params  json.RawMessage `json:"params"`
}

type Job struct {
	ID        int64           `json:"id"`
	JobSign   string          `json:"jobSign"`
	Name      string          `json:"name"`
	Status    string          `json:"status"`
	StartTime int64           `json:"startTime"`
	EndTime   int64           `json:"endTime"`
	Params    json.RawMessage `json:"params"`
	Result    json.RawMessage `json:"result"`
	Actions   []JobAction     `json:"actions"`
}

type StageInfo struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
	Jobs      []Job  `json:"jobs"`
}

type Stage struct {
	Index     int       `json:"index"`
	Name      string    `json:"name"`
	StageInfo StageInfo `json:"stageInfo"`
}

// ActionableJob 是一条可执行任务的操作候选。
type ActionableJob struct {
	Action     string          `json:"action"`
	PipelineID int64           `json:"pipelineId"`
	RunID      int64           `json:"runId"`
	JobID      int64           `json:"jobId"`
	JobName    string          `json:"jobName"`
	StageName  string          `json:"stageName"`
	Status     string          `json:"status"`
	WaitMs     int64           `json:"waitMs"`
	Params     json.RawMessage `json:"params"`
}

var actionableTypes = map[string]bool{
	"RetryPipelineJobRun":  true,
	"SkipPipelineJobRun":   true,
	"StopPipelineJobRun":   true,
	"PassPipelineValidate": true,
	"RefusePipelineValidate": true,
}

// ParseStages 解析 GetPipelineRun 的 stages 字段。
func ParseStages(raw json.RawMessage) []Stage {
	var out []Stage
	_ = json.Unmarshal(raw, &out)
	return out
}

// ActionableJobs 按 actions[] 汇总可执行任务，不靠状态枚举猜测。
func ActionableJobs(detail *RunDetail) []ActionableJob {
	if detail == nil {
		return nil
	}
	out := []ActionableJob{}
	now := time.Now().UnixMilli()
	for _, st := range ParseStages(detail.Stages) {
		stageName := st.StageInfo.Name
		if stageName == "" {
			stageName = st.Name
		}
		for _, j := range st.StageInfo.Jobs {
			for _, act := range j.Actions {
				if act.Disable || !actionableTypes[act.Type] {
					continue
				}
				var wait int64
				if j.StartTime > 0 && (j.Status == "WAITING" || j.Status == "INIT" || j.Status == "RUNNING") {
					wait = now - j.StartTime
					if wait < 0 {
						wait = 0
					}
				}
				out = append(out, ActionableJob{
					Action: act.Type, PipelineID: detail.PipelineID, RunID: detail.PipelineRunID,
					JobID: j.ID, JobName: j.Name, StageName: stageName, Status: j.Status,
					WaitMs: wait, Params: act.Params,
				})
			}
		}
	}
	return out
}

func jobPath(orgID string, pipelineID, runID, jobID int64, action string) string {
	return fmt.Sprintf("/oapi/v1/flow/organizations/%s/pipelines/%d/pipelineRuns/%d/jobs/%d/%s",
		url.PathEscape(orgID), pipelineID, runID, jobID, action)
}

func (c *Client) jobAction(ctx context.Context, method, action string, orgID string, pipelineID, runID, jobID int64, payload any) error {
	_, _, err := c.request(ctx, method, jobPath(orgID, pipelineID, runID, jobID, action), nil, payload)
	return err
}

func (c *Client) RetryJob(ctx context.Context, orgID string, pipelineID, runID, jobID int64) error {
	return c.jobAction(ctx, http.MethodPut, "retry", orgID, pipelineID, runID, jobID, nil)
}

func (c *Client) SkipJob(ctx context.Context, orgID string, pipelineID, runID, jobID int64) error {
	return c.jobAction(ctx, http.MethodPut, "skip", orgID, pipelineID, runID, jobID, nil)
}

func (c *Client) StopJob(ctx context.Context, orgID string, pipelineID, runID, jobID int64) error {
	return c.jobAction(ctx, http.MethodPut, "stop", orgID, pipelineID, runID, jobID, nil)
}

func (c *Client) PassValidate(ctx context.Context, orgID string, pipelineID, runID, jobID int64, payload any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	return c.jobAction(ctx, http.MethodPost, "pass", orgID, pipelineID, runID, jobID, payload)
}

func (c *Client) RefuseValidate(ctx context.Context, orgID string, pipelineID, runID, jobID int64, payload any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	return c.jobAction(ctx, http.MethodPost, "refuse", orgID, pipelineID, runID, jobID, payload)
}
