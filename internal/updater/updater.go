// Package updater 负责 GitHub Release 版本检查与单文件自更新。
package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"flowdeck/internal/version"
)

const (
	DefaultAPIBase = "https://api.github.com"
	Owner          = "liyuliang"
	Repo           = "flowdeck"
	checkTimeout   = 15 * time.Second
	downloadLimit  = 10 * time.Minute
	progressGap    = 120 * time.Millisecond
)

// ErrManualReplace 表示目标目录不可写，已降级下载到临时目录，需用户手动替换。
var ErrManualReplace = errors.New("目标目录无写权限，已下载到临时目录，请手动替换")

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

type Progress struct {
	Downloaded int64 `json:"downloaded"`
	Total      int64 `json:"total"`
	Percent    int   `json:"percent"`
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type releaseResponse struct {
	TagName string         `json:"tag_name"`
	Name    string         `json:"name"`
	Body    string         `json:"body"`
	HTMLURL string         `json:"html_url"`
	Assets  []releaseAsset `json:"assets"`
}

// ExpectedAssetName 返回当前平台对应的 Release 资产名。
func ExpectedAssetName() string {
	switch runtime.GOOS {
	case "windows":
		if runtime.GOARCH == "amd64" {
			return "flowdeck-windows-amd64.exe"
		}
	case "darwin":
		return "flowdeck-macos-universal"
	case "linux":
		if runtime.GOARCH == "amd64" {
			return "flowdeck-linux-amd64"
		}
	}
	return ""
}

// CheckLatest 查询 GitHub Release 最新版本（HTTP client 与 API base 可注入以便测试）。
func CheckLatest(ctx context.Context, hc *http.Client, apiBase, current, owner, repo string) (*UpdateInfo, error) {
	if hc == nil {
		hc = &http.Client{Timeout: checkTimeout}
	}
	if apiBase == "" {
		apiBase = DefaultAPIBase
	}
	if owner == "" {
		owner = Owner
	}
	if repo == "" {
		repo = Repo
	}
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), checkTimeout)
		defer cancel()
	}
	url := strings.TrimRight(apiBase, "/") + "/repos/" + owner + "/" + repo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "flowdeck/"+current)
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("检查更新失败：HTTP %d", resp.StatusCode)
	}
	var rel releaseResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return nil, err
	}
	latest := strings.TrimSpace(rel.TagName)
	if latest == "" {
		latest = strings.TrimSpace(rel.Name)
	}
	if latest == "" {
		return nil, errors.New("Release 缺少版本号")
	}
	isDev := version.IsDev(current)
	info := &UpdateInfo{
		CurrentVersion: current,
		LatestVersion:  latest,
		ReleaseNotes:   rel.Body,
		HtmlUrl:        rel.HTMLURL,
		HasUpdate:      isDev || version.IsNewer(current, latest),
		IsDev:          isDev,
	}
	want := ExpectedAssetName()
	for _, a := range rel.Assets {
		if want != "" && a.Name == want {
			info.AssetName = a.Name
			info.AssetUrl = a.BrowserDownloadURL
			info.AssetSize = a.Size
			break
		}
	}
	info.CanSelfUpdate = info.AssetUrl != ""
	return info, nil
}

// ProgressThrottle 按固定间隔节流进度回调。
type ProgressThrottle struct {
	Gap   time.Duration
	last  time.Time
	mu    sync.Mutex
	emit  func(Progress)
}

func NewProgressThrottle(emit func(Progress)) *ProgressThrottle {
	return &ProgressThrottle{Gap: progressGap, emit: emit}
}

func (t *ProgressThrottle) Notify(p Progress) {
	if t == nil || t.emit == nil {
		return
	}
	t.mu.Lock()
	now := time.Now()
	if !t.last.IsZero() && now.Sub(t.last) < t.Gap && p.Percent < 100 {
		t.mu.Unlock()
		return
	}
	t.last = now
	t.mu.Unlock()
	t.emit(p)
}

// CleanupOldBinary 删除上次更新残留的 .old 可执行文件。
func CleanupOldBinary() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, e := filepath.EvalSymlinks(exe); e == nil {
		exe = resolved
	}
	_ = os.Remove(exe + ".old")
	if runtime.GOOS == "darwin" && strings.HasSuffix(exe, "/Contents/MacOS/flowdeck") {
		app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
		_ = os.Remove(app + ".old")
	}
	return nil
}

// DownloadAndApply 下载匹配资产、替换当前可执行文件并启动新进程。
func DownloadAndApply(ctx context.Context, hc *http.Client, info *UpdateInfo, progress func(Progress)) error {
	if info == nil || info.AssetUrl == "" {
		return errors.New("未找到当前平台的更新资产")
	}
	if hc == nil {
		hc = &http.Client{}
	}
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), downloadLimit)
		defer cancel()
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, e := filepath.EvalSymlinks(exe); e == nil {
		exe = resolved
	}
	tempDir := filepath.Dir(exe)
	tmp, err := os.CreateTemp(tempDir, ".flowdeck-update-*")
	if err != nil {
		if runtime.GOOS == "windows" {
			tmp, err = os.CreateTemp(os.TempDir(), "flowdeck-update-*.exe")
		}
		if err != nil {
			return err
		}
		tempDir = os.TempDir()
	}
	tmpPath := tmp.Name()
	keepTemp := false
	defer func() {
		if !keepTemp {
			_ = os.Remove(tmpPath)
		}
	}()

	manual := tempDir != filepath.Dir(exe)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.AssetUrl, nil)
	if err != nil {
		tmp.Close()
		return err
	}
	resp, err := hc.Do(req)
	if err != nil {
		tmp.Close()
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		tmp.Close()
		return fmt.Errorf("下载更新失败：HTTP %d", resp.StatusCode)
	}
	total := resp.ContentLength
	if total <= 0 {
		total = info.AssetSize
	}
	throttle := NewProgressThrottle(progress)
	buf := make([]byte, 32*1024)
	var downloaded int64
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := tmp.Write(buf[:n]); werr != nil {
				tmp.Close()
				return werr
			}
			downloaded += int64(n)
			pct := 0
			if total > 0 {
				pct = int(downloaded * 100 / total)
				if pct > 100 {
					pct = 100
				}
			}
			throttle.Notify(Progress{Downloaded: downloaded, Total: total, Percent: pct})
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			tmp.Close()
			return readErr
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if info.AssetSize > 0 && downloaded != info.AssetSize {
		return fmt.Errorf("更新文件校验失败：期望 %d 字节，实际 %d 字节", info.AssetSize, downloaded)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(tmpPath, 0o755); err != nil {
			return err
		}
	}
	if manual {
		keepTemp = true
		return fmt.Errorf("%w：%s", ErrManualReplace, tmpPath)
	}

	throttle.Notify(Progress{Downloaded: downloaded, Total: total, Percent: 100})

	oldPath := exe + ".old"
	_ = os.Remove(oldPath)
	if err := os.Rename(exe, oldPath); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, exe); err != nil {
		_ = os.Rename(oldPath, exe)
		return err
	}
	cmd := exec.Command(exe)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	if err := cmd.Start(); err != nil {
		_ = os.Rename(oldPath, exe)
		return err
	}
	return nil
}
