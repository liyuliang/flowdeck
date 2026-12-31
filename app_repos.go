package main

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"flowdeck/internal/store"
	"flowdeck/internal/yunxiao"
)

type RepoFilter struct {
	Keyword string `json:"keyword"`
	Nav     string `json:"nav"`
	GroupID int64  `json:"groupId"`
	Sort    string `json:"sort"`
}

type RepoListResult struct {
	Items     []store.RepositoryRecord `json:"items"`
	Counts    map[string]int           `json:"counts"`
	RelCounts map[int64]int            `json:"relCounts"`
}

type NamespaceNode struct {
	GroupID    int64           `json:"groupId"`
	ParentID   int64           `json:"parentId"`
	Name       string          `json:"name"`
	Path       string          `json:"path"`
	FullPath   string          `json:"fullPath"`
	Visibility string          `json:"visibility"`
	Count      int             `json:"count"`
	Children   []NamespaceNode `json:"children,omitempty"`
}

type RepoPipelineLink struct {
	PipelineID   int64  `json:"pipelineId"`
	Name         string `json:"name"`
	RelationType string `json:"relationType"`
	Sign         string `json:"sign"`
	Branch       string `json:"branch"`
}

type RepoDetailView struct {
	Repo      store.RepositoryRecord `json:"repo"`
	Pipelines []RepoPipelineLink     `json:"pipelines"`
}

type RepoSyncResult struct {
	Repositories int `json:"repositories"`
	Groups       int `json:"groups"`
	Errors       int `json:"errors"`
}

func repoMatches(repo store.RepositoryRecord, key string) bool {
	k := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(key), ".git"))
	if k == "" {
		return false
	}
	candidates := []string{repo.Path, repo.HTTPURL, repo.WebURL}
	if len(repo.Name) >= 4 {
		candidates = append(candidates, repo.Name)
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		v := strings.ToLower(strings.TrimSuffix(c, ".git"))
		if strings.Contains(v, k) || strings.Contains(k, v) {
			return true
		}
	}
	return false
}

func namespaceIDFor(r yunxiao.Repository, groups []store.NamespaceRecord) int64 {
	hay := strings.ToLower(r.Path + " " + r.WebURL + " " + r.HTTPURL)
	var best store.NamespaceRecord
	for _, g := range groups {
		p := strings.ToLower(g.FullPath)
		if p != "" && strings.Contains(hay, p) && len(p) > len(best.FullPath) {
			best = g
		}
	}
	return best.GroupID
}

// SyncRepositories 分页同步代码组与代码库到本地缓存。
func (a *App) SyncRepositories() (*RepoSyncResult, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 4*time.Minute)
	defer cancel()
	res := &RepoSyncResult{}

	groups := []store.NamespaceRecord{}
	for page := 1; page <= 50; page++ {
		list, err := a.api.ListNamespaces(ctx, org, page, 100)
		if err != nil {
			res.Errors++
			break
		}
		for _, g := range list {
			groups = append(groups, store.NamespaceRecord{
				GroupID: g.ID, ParentID: g.ParentID, Name: g.Name, Path: g.Path,
				FullPath: g.FullPath, PathWithNamespace: g.PathWithNamespace,
				Kind: g.Kind, Visibility: g.Visibility, WebURL: g.WebURL,
			})
		}
		if len(list) < 100 {
			break
		}
	}
	if len(groups) > 0 {
		if err := a.db.UpsertCodeGroups(org, groups); err != nil {
			return nil, err
		}
		res.Groups = len(groups)
	}

	repos := []store.RepositoryRecord{}
	for page := 1; page <= 200; page++ {
		list, err := a.api.ListRepositories(ctx, org, page, 100, "last_activity_at", "desc")
		if err != nil {
			res.Errors++
			break
		}
		for _, r := range list {
			repos = append(repos, store.RepositoryRecord{
				RepoID: r.ID, Name: r.Name, Path: r.Path, HTTPURL: r.HTTPURL, SSHURL: r.SSHURL,
				WebURL: r.WebURL, DefaultBranch: r.DefaultBranch, Visibility: r.Visibility,
				AccessLevel: r.AccessLevel, Archived: r.Archived, LastActivityAt: r.LastActivityAt,
				NamespaceID: namespaceIDFor(r, groups),
			})
		}
		if len(list) < 100 {
			break
		}
	}
	if len(repos) > 0 {
		if err := a.db.UpsertRepositories(org, repos); err != nil {
			return nil, err
		}
		res.Repositories = len(repos)
	}
	a.db.AddAudit("sync_repositories", "", "repositories="+strconv.Itoa(res.Repositories), "ok")
	return res, nil
}

// ListRepositories 从本地缓存检索、筛选与排序代码库。
func (a *App) ListRepositories(filter RepoFilter) (*RepoListResult, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	repos, err := a.db.ListRepositories(org)
	if err != nil {
		return nil, err
	}
	groups, err := a.db.ListCodeGroups(org)
	if err != nil {
		return nil, err
	}
	links, err := a.db.ListRepoPipelines(org)
	if err != nil {
		return nil, err
	}
	relByID := map[int64]int{}
	for _, l := range links {
		seen := map[int64]bool{}
		for _, r := range repos {
			if !seen[r.RepoID] && repoMatches(r, l.RepoKey) {
				seen[r.RepoID] = true
				relByID[r.RepoID]++
			}
		}
	}
	groupIDs := map[int64]bool{}
	if filter.GroupID > 0 {
		groupIDs[filter.GroupID] = true
		for {
			changed := false
			for _, g := range groups {
				if groupIDs[g.GroupID] && !groupIDs[g.ParentID] {
					groupIDs[g.ParentID] = true
					changed = true
				}
			}
			if !changed {
				break
			}
		}
	}
	kw := strings.ToLower(strings.TrimSpace(filter.Keyword))
	out := []store.RepositoryRecord{}
	counts := map[string]int{"all": len(repos), "mine": 0, "fav": 0, "archived": 0}
	for _, r := range repos {
		if r.AccessLevel >= 30 {
			counts["mine"]++
		}
		if r.Fav {
			counts["fav"]++
		}
		if r.Archived {
			counts["archived"]++
		}
		switch filter.Nav {
		case "mine":
			if r.AccessLevel < 30 {
				continue
			}
		case "fav":
			if !r.Fav {
				continue
			}
		case "archived":
			if !r.Archived {
				continue
			}
		case "active":
			if r.Archived {
				continue
			}
		}
		if filter.GroupID > 0 && !groupIDs[r.NamespaceID] {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(r.Name+" "+r.Path), kw) {
			continue
		}
		out = append(out, r)
	}
	if filter.Sort == "name" {
		for i := 1; i < len(out); i++ {
			for j := i; j > 0 && strings.ToLower(out[j].Name) < strings.ToLower(out[j-1].Name); j-- {
				out[j], out[j-1] = out[j-1], out[j]
			}
		}
	}
	return &RepoListResult{Items: out, Counts: counts, RelCounts: relByID}, nil
}

// ListNamespaceTree 构建代码组树并按本地仓库聚合计数。
func (a *App) ListNamespaceTree() ([]NamespaceNode, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	groups, err := a.db.ListCodeGroups(org)
	if err != nil {
		return nil, err
	}
	repos, err := a.db.ListRepositories(org)
	if err != nil {
		return nil, err
	}
	counts := map[int64]int{}
	for _, r := range repos {
		if r.NamespaceID > 0 {
			counts[r.NamespaceID]++
		}
	}
	nodes := map[int64]*NamespaceNode{}
	roots := []*NamespaceNode{}
	for _, g := range groups {
		nodes[g.GroupID] = &NamespaceNode{
			GroupID: g.GroupID, ParentID: g.ParentID, Name: g.Name, Path: g.Path,
			FullPath: g.FullPath, Visibility: g.Visibility, Count: counts[g.GroupID],
		}
	}
	for _, g := range groups {
		n := nodes[g.GroupID]
		if p := nodes[g.ParentID]; p != nil && p != n {
			p.Children = append(p.Children, *n)
		} else {
			roots = append(roots, n)
		}
	}
	// 按 fullPath 排序并累加子树计数。
	var build func([]*NamespaceNode) []NamespaceNode
	build = func(list []*NamespaceNode) []NamespaceNode {
		out := make([]NamespaceNode, 0, len(list))
		for _, n := range list {
			cp := *n
			cp.Children = build(collectPtrs(n.Children))
			for _, c := range cp.Children {
				cp.Count += c.Count
			}
			out = append(out, cp)
		}
		for i := 1; i < len(out); i++ {
			for j := i; j > 0 && out[j].FullPath < out[j-1].FullPath; j-- {
				out[j], out[j-1] = out[j-1], out[j]
			}
		}
		return out
	}
	return build(roots), nil
}

func collectPtrs(list []NamespaceNode) []*NamespaceNode {
	out := make([]*NamespaceNode, 0, len(list))
	for i := range list {
		out = append(out, &list[i])
	}
	return out
}

// GetRepositoryDetail 返回代码库及其关联流水线。
func (a *App) GetRepositoryDetail(repoID int64) (*RepoDetailView, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	if err := a.withDB(); err != nil {
		return nil, err
	}
	repos, err := a.db.ListRepositories(org)
	if err != nil {
		return nil, err
	}
	var target *store.RepositoryRecord
	for i := range repos {
		if repos[i].RepoID == repoID {
			target = &repos[i]
			break
		}
	}
	if target == nil {
		return nil, errors.New("未找到代码库")
	}
	links, err := a.db.ListRepoPipelines(org)
	if err != nil {
		return nil, err
	}
	pipes, err := a.db.ListPipelines(org)
	if err != nil {
		return nil, err
	}
	nameByID := map[int64]string{}
	for _, p := range pipes {
		nameByID[p.PipelineID] = p.Name
	}
	out := []RepoPipelineLink{}
	for _, l := range links {
		if !repoMatches(*target, l.RepoKey) {
			continue
		}
		out = append(out, RepoPipelineLink{
			PipelineID: l.PipelineID, Name: nameByID[l.PipelineID],
			RelationType: l.RelationType, Sign: l.Sign, Branch: l.DefaultBranch,
		})
	}
	return &RepoDetailView{Repo: *target, Pipelines: out}, nil
}

// ToggleRepositoryFavorite 收藏或取消收藏代码库。
func (a *App) ToggleRepositoryFavorite(repoID int64, fav bool) error {
	org, err := a.orgID()
	if err != nil {
		return err
	}
	if err := a.withDB(); err != nil {
		return err
	}
	return a.db.ToggleRepositoryFavorite(org, repoID, fav)
}

// SetRepositoryLocalPath 设置代码库本机工作目录，供终端继承。
func (a *App) SetRepositoryLocalPath(repoID int64, path string) error {
	org, err := a.orgID()
	if err != nil {
		return err
	}
	if err := a.withDB(); err != nil {
		return err
	}
	return a.db.SetRepositoryLocalPath(org, repoID, path)
}

// ListRepositoryRefs 查询代码库分支或 Tag，供分支矩阵选择器使用。
func (a *App) ListRepositoryRefs(repoID int64, kind, keyword string) ([]yunxiao.Ref, error) {
	org, err := a.orgID()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	return a.api.ListRefs(ctx, org, repoID, kind, keyword, 1, 100)
}

// RepoWebViewURL 返回代码库网页地址（供前端打开浏览器）。
func (a *App) RepoWebViewURL(repoID int64) (string, error) {
	org, err := a.orgID()
	if err != nil {
		return "", err
	}
	if err := a.withDB(); err != nil {
		return "", err
	}
	repos, err := a.db.ListRepositories(org)
	if err != nil {
		return "", err
	}
	for _, r := range repos {
		if r.RepoID == repoID {
			if _, err := url.Parse(r.WebURL); err != nil {
				return "", err
			}
			return r.WebURL, nil
		}
	}
	return "", errors.New("未找到代码库")
}
