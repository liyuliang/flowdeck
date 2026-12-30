package projectcheck

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCollectCommitsWithTempRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=liyuliang", "GIT_COMMITTER_NAME=liyuliang",
			"GIT_AUTHOR_EMAIL=a@b.c", "GIT_COMMITTER_EMAIL=a@b.c")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, string(out))
		}
	}
	run("init", "-q")
	write := func(name, body, msg string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		run("add", name)
		envDate := time.Now().Format(time.RFC3339)
		c := exec.Command("git", "-C", dir, "commit", "-q", "-m", msg)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=liyuliang", "GIT_COMMITTER_NAME=liyuliang",
			"GIT_AUTHOR_EMAIL=a@b.c", "GIT_COMMITTER_EMAIL=a@b.c",
			"GIT_AUTHOR_DATE="+envDate, "GIT_COMMITTER_DATE="+envDate)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("commit: %s", string(out))
		}
	}
	write("a.txt", "1", "feat: add api")
	write("b.txt", "2", "feat: add api") // 相同作者+信息去重
	write("c.txt", "3", "fix: null pointer")

	since := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	until := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	commits, err := CollectCommits(context.Background(), dir, since, until, "--all", true, map[string]string{"liyuliang": "黎宇亮"})
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 2 {
		t.Fatalf("expected 2 deduped commits, got %d: %+v", len(commits), commits)
	}
	if commits[0].Author != "黎宇亮" {
		t.Fatalf("author map not applied: %+v", commits[0])
	}
	if _, err := CollectCommits(context.Background(), dir, since+";rm -rf /", until, "", true, nil); err == nil {
		t.Fatal("expected invalid date error")
	}
	if _, err := CollectCommits(context.Background(), dir, since, until, "--upload-pack=evil", true, nil); err == nil {
		t.Fatal("expected invalid branch arg error")
	}
}

func TestSummarizeProviders(t *testing.T) {
	var gotPath, gotHeader, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotHeader = r.URL.Path, r.Header.Get("x-api-key")
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		b, _ := json.Marshal(body)
		gotBody = string(b)
		if gotPath == "/v1/messages" {
			_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"## 黎宇亮 — 接口\n\n### 新功能\n- 做了接口功能"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"## 黎宇亮 — 接口"}}]}`))
	}))
	defer srv.Close()
	cfg := AIConfig{Provider: "anthropic", BaseURL: srv.URL, Model: "Nova", MaxTokens: 4096}
	text, err := Summarize(context.Background(), cfg, "k1", "demo", "2026-12-01", "2026-12-14", "[2026-12-01] 黎宇亮 | feat")
	if err != nil || !strings.Contains(text, "接口") {
		t.Fatalf("anthropic: text=%q err=%v", text, err)
	}
	if gotPath != "/v1/messages" || gotHeader != "k1" || !strings.Contains(gotBody, `"system"`) {
		t.Fatalf("anthropic request: %s %s %s", gotPath, gotHeader, gotBody)
	}
	cfg.Provider = "openai"
	cfg.BaseURL = srv.URL + "/v1/"
	cfg.Temperature = 0.3
	text, err = Summarize(context.Background(), cfg, "k2", "demo", "2026-12-01", "2026-12-14", "[2026-12-01] 黎宇亮 | feat")
	if err != nil || !strings.Contains(text, "黎宇亮") {
		t.Fatalf("openai: text=%q err=%v", text, err)
	}
	if gotPath != "/v1/chat/completions" {
		t.Fatalf("openai path=%s", gotPath)
	}
}

func TestDateRangeAndReportFallback(t *testing.T) {
	s, e, err := DateRange(time.Now(), Schedule{PeriodDays: 14, AlignToMonday: true}, "", "")
	if err != nil || s > e {
		t.Fatalf("date range: %s ~ %s %v", s, e, err)
	}
	dir := t.TempDir()
	cfg := DefaultConfig()
	cfg.AI.BaseURL = "http://127.0.0.1:1"
	cfg.AI.APIKey = "bad"
	cfg.AI.APIKeyEnv = "UNSET_ENV_FOR_FLOWDECK_TEST"
	// 无 git 仓库时应报错
	if _, err := Generate(context.Background(), cfg, GenerateRequest{RepoPath: dir, Since: "2026-12-01", Until: "2026-12-02"}); err == nil {
		t.Fatal("expected git error")
	}
}
