package main

import (
	"path/filepath"
	"strings"
	"testing"

	"flowdeck/internal/store"
)

func newSecurityTestApp(t *testing.T) *App {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "security.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &App{db: db}
}

func TestMasterPasswordLifecycle(t *testing.T) {
	a := newSecurityTestApp(t)
	status, err := a.GetSecurityStatus()
	if err != nil {
		t.Fatal(err)
	}
	if status.HasMasterPassword || status.Locked || status.AutoLockMinutes != 10 {
		t.Fatalf("初始安全状态异常: %+v", status)
	}
	if err := a.SetMasterPassword("", "short"); err == nil {
		t.Fatal("短密码应被拒绝")
	}
	if err := a.SetMasterPassword("", "flowdeck-pass-2026"); err != nil {
		t.Fatal(err)
	}
	if err := a.Lock(); err != nil {
		t.Fatal(err)
	}
	if err := a.requireUnlocked(); err == nil {
		t.Fatal("锁定态应拒绝敏感操作")
	}
	if _, err := a.ExportReport(ExportReportRequest{Type: "runs", Format: "csv", Path: filepath.Join(t.TempDir(), "x.csv")}); err == nil || !strings.Contains(err.Error(), "已锁定") {
		t.Fatalf("锁定态导出应被拒绝: %v", err)
	}
	ok, err := a.VerifyMasterPassword("wrong-password")
	if err != nil || ok {
		t.Fatalf("错误密码应校验失败: ok=%v err=%v", ok, err)
	}
	ok, err = a.VerifyMasterPassword("flowdeck-pass-2026")
	if err != nil || !ok {
		t.Fatalf("正确密码应解锁: ok=%v err=%v", ok, err)
	}
	if err := a.requireUnlocked(); err != nil {
		t.Fatalf("解锁后仍被拒绝: %v", err)
	}
	if err := a.SetMasterPassword("wrong", "new-pass-2026"); err == nil {
		t.Fatal("修改密码时旧密码错误应被拒绝")
	}
	if err := a.SetMasterPassword("flowdeck-pass-2026", "new-pass-2026"); err != nil {
		t.Fatal(err)
	}
	if err := a.Lock(); err != nil {
		t.Fatal(err)
	}
	ok, err = a.VerifyMasterPassword("flowdeck-pass-2026")
	if err != nil || ok {
		t.Fatal("旧密码修改后不应再生效")
	}
	ok, err = a.VerifyMasterPassword("new-pass-2026")
	if err != nil || !ok {
		t.Fatal("新密码应生效")
	}
	if err := a.ClearMasterPassword("wrong"); err == nil {
		t.Fatal("关闭锁屏时密码错误应被拒绝")
	}
	if err := a.ClearMasterPassword("new-pass-2026"); err != nil {
		t.Fatal(err)
	}
	status, err = a.GetSecurityStatus()
	if err != nil {
		t.Fatal(err)
	}
	if status.HasMasterPassword || status.Locked {
		t.Fatalf("清除后应无主密码且未锁定: %+v", status)
	}
	if err := a.Lock(); err == nil {
		t.Fatal("未设置主密码时不应可锁定")
	}
}

func TestSecurityPersistsAcrossStart(t *testing.T) {
	a := newSecurityTestApp(t)
	if err := a.SetMasterPassword("", "persist-pass-2026"); err != nil {
		t.Fatal(err)
	}
	restarted := &App{db: a.db}
	restarted.initSecurity()
	status, err := restarted.GetSecurityStatus()
	if err != nil {
		t.Fatal(err)
	}
	if !status.HasMasterPassword || !status.Locked {
		t.Fatalf("重启后应为锁定态: %+v", status)
	}
}
