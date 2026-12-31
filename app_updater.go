package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"flowdeck/internal/updater"
	"flowdeck/internal/version"
)

type UpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseNotes   string `json:"releaseNotes"`
	HtmlUrl        string `json:"htmlUrl"`
	AssetName      string `json:"assetName"`
	AssetUrl       string `json:"assetUrl"`
	AssetSize      int64  `json:"assetSize"`
	HasUpdate      bool   `json:"hasUpdate"`
	IsDev          bool   `json:"isDev"`
	CanSelfUpdate  bool   `json:"canSelfUpdate"`
}

type UpdateProgressEvent struct {
	Downloaded int64 `json:"downloaded"`
	Total      int64 `json:"total"`
	Percent    int   `json:"percent"`
}

func fromUpdaterInfo(info *updater.UpdateInfo) *UpdateInfo {
	if info == nil {
		return nil
	}
	return &UpdateInfo{
		CurrentVersion: info.CurrentVersion, LatestVersion: info.LatestVersion,
		ReleaseNotes: info.ReleaseNotes, HtmlUrl: info.HtmlUrl,
		AssetName: info.AssetName, AssetUrl: info.AssetUrl, AssetSize: info.AssetSize,
		HasUpdate: info.HasUpdate, IsDev: info.IsDev, CanSelfUpdate: info.CanSelfUpdate,
	}
}

func (a *App) checkClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

// CheckForUpdate 检查 GitHub Release；manual=true 时由用户主动触发。
func (a *App) CheckForUpdate(manual bool) (*UpdateInfo, error) {
	ctx, cancel := context.WithTimeout(a.baseCtx(), 15*time.Second)
	defer cancel()
	info, err := updater.CheckLatest(ctx, a.checkClient(), updater.DefaultAPIBase, version.Version, updater.Owner, updater.Repo)
	if err != nil {
		return nil, err
	}
	out := fromUpdaterInfo(info)
	a.updMu.Lock()
	a.lastUpdate = info
	a.updMu.Unlock()
	return out, nil
}

// DownloadAndInstallUpdate 下载匹配资产并替换当前程序，成功后重启。
func (a *App) DownloadAndInstallUpdate() error {
	a.updMu.Lock()
	info := a.lastUpdate
	a.updMu.Unlock()
	if info == nil {
		var err error
		info, err = updater.CheckLatest(a.baseCtx(), a.checkClient(), updater.DefaultAPIBase, version.Version, updater.Owner, updater.Repo)
		if err != nil {
			return err
		}
	}
	err := updater.DownloadAndApply(a.baseCtx(), &http.Client{Timeout: 10 * time.Minute}, info, func(p updater.Progress) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "updater:progress", UpdateProgressEvent{
				Downloaded: p.Downloaded, Total: p.Total, Percent: p.Percent,
			})
		}
	})
	if errors.Is(err, updater.ErrManualReplace) {
		return err
	}
	if err != nil {
		return err
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		runtime.Quit(a.ctx)
	}()
	return nil
}

// OpenUpdatePage 在系统浏览器打开 GitHub Release 页面。
func (a *App) OpenUpdatePage() error {
	a.updMu.Lock()
	info := a.lastUpdate
	a.updMu.Unlock()
	url := ""
	if info != nil {
		url = info.HtmlUrl
	}
	if url == "" {
		url = "https://github.com/" + updater.Owner + "/" + updater.Repo + "/releases/latest"
	}
	runtime.BrowserOpenURL(a.ctx, url)
	return nil
}

// startupUpdateCheck 启动后延迟 2.5 秒静默检查，仅发现新版本时推送事件。
func (a *App) startupUpdateCheck() {
	go func() {
		time.Sleep(2500 * time.Millisecond)
		if version.IsDev(version.Version) {
			return
		}
		info, err := a.CheckForUpdate(false)
		if err != nil || info == nil || !info.HasUpdate {
			return
		}
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "updater:available", info)
		}
	}()
}
