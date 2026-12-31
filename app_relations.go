package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"flowdeck/internal/store"
	"flowdeck/internal/yunxiao"
)

type RelationFilter struct {
	PipelineID   int64  `json:"pipelineId"`
	RelationType string `json:"relationType"`
}

type RelationNode struct {
	PipelineID int64  `json:"pipelineId"`
	Name       string `json:"name"`
	Upstream   int    `json:"upstream"`
	Downstream int    `json:"downstream"`
	Cycle      bool   `json:"cycle"`
}

type RelationEdge struct {
	From       int64  `json:"from"`
	To         int64  `json:"to"`
	Type       string `json:"type"`
	Confidence string `json:"confidence"`
	Evidence   string `json:"evidence"`
}

type RelationGraph struct {
	Nodes  []RelationNode `json:"nodes"`
	Edges  []RelationEdge `json:"edges"`
	Cycles [][]int64      `json:"cycles"`
}

type RelationDetailView struct {
	PipelineID int64           `json:"pipelineId"`
	Upstream   []RelationEdge  `json:"upstream"`
	Downstream []RelationEdge  `json:"downstream"`
	Cycle      bool            `json:"cycle"`
}

type RelationSyncResult struct {
	Pipelines int `json:"pipelines"`
	Relations int `json:"relations"`
	Links     int `json:"links"`
	Errors    int `json:"errors"`
}

func detectCycles(nodes []int64, edges []RelationEdge) ([][]int64, map[int64]bool) {
	adj := map[int64][]int64{}
	for _, e := range edges {
		adj[e.From] = append(adj[e.From], e.To)
	}
	state := map[int64]int{}
	stack := []int64{}
	cycles := [][]int64{}
	cycNodes := map[int64]bool{}
	var dfs func(int64)
	dfs = func(u int64) {
		state[u] = 1
		stack = append(stack, u)
		for _, v := range adj[u] {
			if state[v] == 1 {
				idx := 0
				for i, x := range stack {
					if x == v {
						idx = i
						break
					}
				}
				cyc := append(append([]int64{}, stack[idx:]...), v)
				if len(cycles) < 20 {
					cycles = append(cycles, cyc)
				}
				for _, x := range cyc {
					cycNodes[x] = true
				}
			} else if state[v] == 0 {
				dfs(v)
			}
		}
		stack = stack[:len(stack)-1]
		state[u] = 2
	}
	for _, n := range nodes {
		if state[n] == 0 {
			dfs(n)
		}
	}
	return cycles, cycNodes
}

// SyncRelations 从流水线配置与云效关联接口推导上下游边与仓库关联，写入本地缓存。
func (a *App) SyncRelations(pipelineIDs []int64) (*RelationSyncResult, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 4*time.Minute)
	defer cancel()
	if len(pipelineIDs) == 0 {
		pipes, err := a.db.ListPipelines(org)
		if err != nil {
			return nil, err
		}
		for _, p := range pipes {
			pipelineIDs = append(pipelineIDs, p.PipelineID)
		}
	}
	res := &RelationSyncResult{Pipelines: len(pipelineIDs)}
	existing, err := a.db.ListRelations(org)
	if err != nil {
		return nil, err
	}
	inScope := map[int64]bool{}
	for _, id := range pipelineIDs {
		inScope[id] = true
	}
	relations := []store.RelationRecord{}
	for _, r := range existing {
		if !inScope[r.FromPipelineID] && r.RelationType != "local_manual" {
			relations = append(relations, r)
		}
	}
	existingLinks, err := a.db.ListRepoPipelines(org)
	if err != nil {
		return nil, err
	}
	repoLinks := []store.RepoPipelineRecord{}
	seenLink := map[string]bool{}
	for _, l := range existingLinks {
		if !inScope[l.PipelineID] {
			repoLinks = append(repoLinks, l)
			seenLink[l.RepoKey+"|"+strconv.FormatInt(l.PipelineID, 10)+"|"+l.RelationType] = true
		}
	}
	addLink := func(l store.RepoPipelineRecord) {
		key := l.RepoKey + "|" + strconv.FormatInt(l.PipelineID, 10) + "|" + l.RelationType
		if seenLink[key] {
			return
		}
		seenLink[key] = true
		repoLinks = append(repoLinks, l)
	}
	for _, id := range pipelineIDs {
		detail, err := a.api.GetPipeline(ctx, org, id)
		if err != nil {
			res.Errors++
			continue
		}
		edges, refs := yunxiao.ExtractDerivedEdges(detail)
		for _, e := range edges {
			conf := e.Confidence
			ev := e.Evidence
			relations = append(relations, store.RelationRecord{
				FromPipelineID: id, ToPipelineID: e.ToPipelineID,
				RelationType: e.RelationType, Confidence: conf, Evidence: ev,
			})
		}
		for _, r := range refs {
			addLink(store.RepoPipelineRecord{
				RepoKey: r.Key, PipelineID: id, RelationType: r.RelationType,
				Sign: r.Sign, DefaultBranch: r.DefaultBranch, ServiceConnectionID: r.ServiceConnectionID,
			})
		}
		if apiRelations, err := a.api.ListPipelineRelations(ctx, org, id); err == nil {
			for _, ar := range apiRelations {
				to, err := strconv.ParseInt(ar.TargetID, 10, 64)
				if err != nil || to == id {
					continue
				}
				kind := ar.Type
				if kind == "" {
					kind = "runtime"
				}
				relations = append(relations, store.RelationRecord{
					FromPipelineID: id, ToPipelineID: to, RelationType: kind,
					Confidence: "low", Evidence: "api",
				})
			}
		}
	}
	if err := a.db.ReplaceRelations(org, relations); err != nil {
		return nil, err
	}
	if err := a.db.ReplaceRepoPipelines(org, repoLinks); err != nil {
		return nil, err
	}
	res.Relations = len(relations)
	res.Links = len(repoLinks)
	a.db.AddAudit("sync_relations", "", fmt.Sprintf("pipelines=%d relations=%d links=%d", res.Pipelines, res.Relations, res.Links), "ok")
	return res, nil
}

// ListRelations 返回调用关系图（含节点计数与环检测）。
func (a *App) ListRelations(filter RelationFilter) (*RelationGraph, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	records, err := a.db.ListRelations(org)
	if err != nil {
		return nil, err
	}
	pipes, err := a.db.ListPipelines(org)
	if err != nil {
		return nil, err
	}
	nameByID := map[int64]string{}
	nodeSet := map[int64]bool{}
	for _, p := range pipes {
		nameByID[p.PipelineID] = p.Name
		nodeSet[p.PipelineID] = true
	}
	edges := []RelationEdge{}
	for _, r := range records {
		if filter.RelationType != "" && r.RelationType != filter.RelationType {
			continue
		}
		nodeSet[r.FromPipelineID] = true
		nodeSet[r.ToPipelineID] = true
		edges = append(edges, RelationEdge{
			From: r.FromPipelineID, To: r.ToPipelineID, Type: r.RelationType,
			Confidence: r.Confidence, Evidence: r.Evidence,
		})
	}
	nodes := make([]int64, 0, len(nodeSet))
	for id := range nodeSet {
		nodes = append(nodes, id)
	}
	cycles, cycNodes := detectCycles(nodes, edges)
	up, down := map[int64]int{}, map[int64]int{}
	for _, e := range edges {
		down[e.From]++
		up[e.To]++
	}
	out := make([]RelationNode, 0, len(nodes))
	for _, id := range nodes {
		out = append(out, RelationNode{
			PipelineID: id, Name: nameByID[id], Upstream: up[id], Downstream: down[id], Cycle: cycNodes[id],
		})
	}
	return &RelationGraph{Nodes: out, Edges: edges, Cycles: cycles}, nil
}

// GetPipelineRelations 返回单条流水线的上下游与环状态。
func (a *App) GetPipelineRelations(pipelineID int64) (*RelationDetailView, error) {
	graph, err := a.ListRelations(RelationFilter{})
	if err != nil {
		return nil, err
	}
	view := &RelationDetailView{PipelineID: pipelineID, Upstream: []RelationEdge{}, Downstream: []RelationEdge{}}
	for _, e := range graph.Edges {
		if e.To == pipelineID {
			view.Upstream = append(view.Upstream, e)
		}
		if e.From == pipelineID {
			view.Downstream = append(view.Downstream, e)
		}
	}
	for _, n := range graph.Nodes {
		if n.PipelineID == pipelineID {
			view.Cycle = n.Cycle
			break
		}
	}
	return view, nil
}
