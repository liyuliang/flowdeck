package updater

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"flowdeck/internal/version"
)

func TestCheckLatest(t *testing.T) {
	asset := ExpectedAssetName()
	if asset == "" {
		t.Fatal("当前平台缺少预期资产名")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/liyuliang/flowdeck/releases/latest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Errorf("missing Accept header")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v9.9.9",
			"body":     "release notes",
			"html_url": "https://github.com/liyuliang/flowdeck/releases/tag/v9.9.9",
			"assets": []map[string]any{
				{"name": asset, "browser_download_url": "https://example.test/" + asset, "size": 1024},
				{"name": "other.bin", "browser_download_url": "https://example.test/other.bin", "size": 1},
			},
		})
	}))
	defer srv.Close()

	info, err := CheckLatest(nil, srv.Client(), srv.URL, "v1.0.0", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !info.HasUpdate || info.IsDev || !info.CanSelfUpdate {
		t.Fatalf("unexpected flags: %+v", info)
	}
	if info.AssetName != asset || info.AssetSize != 1024 || info.ReleaseNotes != "release notes" {
		t.Fatalf("unexpected info: %+v", info)
	}
	dev, err := CheckLatest(nil, srv.Client(), srv.URL, "dev", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !dev.IsDev || !dev.HasUpdate {
		t.Fatalf("dev build check: %+v", dev)
	}
}

func TestProgressThrottle(t *testing.T) {
	var got []Progress
	th := NewProgressThrottle(func(p Progress) { got = append(got, p) })
	th.Gap = 120 * time.Millisecond
	for i := 1; i <= 5; i++ {
		th.Notify(Progress{Percent: i})
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 throttled event, got %d", len(got))
	}
	th.Notify(Progress{Downloaded: 100, Total: 100, Percent: 100})
	if len(got) != 2 || got[1].Percent != 100 {
		t.Fatalf("final 100%% not delivered: %+v", got)
	}
	if version.IsDev("build-20261231-abc") != true {
		t.Fatal("build version should be dev")
	}
}

func TestDownloadAndApplyRequiresAsset(t *testing.T) {
	if err := DownloadAndApply(nil, nil, &UpdateInfo{}, nil); err == nil {
		t.Fatal("expected error when asset url missing")
	}
}
