package appconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.json")
	s, err := openStoreAt(path)
	if err != nil {
		t.Fatalf("openStoreAt: %v", err)
	}
	if got := s.Get(); got != Default() {
		t.Fatalf("unexpected defaults: %+v", got)
	}
	if err := s.Update(func(c *Config) {
		c.ClientID = "cid"
		c.OrgID = "org-1"
		c.OrgName = "测试组织"
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config file not written: %v", err)
	}
	s2, err := openStoreAt(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	got := s2.Get()
	if got.ClientID != "cid" || got.OrgID != "org-1" || got.OrgName != "测试组织" || got.BaseURL != CenterBaseURL || got.RedirectURI != DefaultRedirectURI {
		t.Fatalf("unexpected reloaded config: %+v", got)
	}
}

func TestStoreCorruptedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := openStoreAt(path); err == nil {
		t.Fatalf("expected error for corrupted config")
	}
}

func TestMemoryStore(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Update(func(c *Config) { c.OrgID = "x" }); err != nil {
		t.Fatal(err)
	}
	if s.Get().OrgID != "x" {
		t.Fatalf("memory store not updated: %+v", s.Get())
	}
}
