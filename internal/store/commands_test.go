package store

import (
	"path/filepath"
	"testing"
)

func TestLocalCommandsAndHistory(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "commands.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if err := s.UpsertLocalCommand(LocalCommand{
		Name: "查看日志", Command: "echo $RUN_ID", Cwd: "D:/logs",
		EnvJSON: `{"FOO":"bar"}`, Confirm: true, ShowInRun: true,
	}); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListLocalCommands()
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %+v", err, list)
	}
	if list[0].Name != "查看日志" || !list[0].Confirm || !list[0].ShowInRun {
		t.Fatalf("unexpected command: %+v", list[0])
	}
	if err := s.UpsertLocalCommand(LocalCommand{ID: list[0].ID, Name: "更新日志", Command: "echo ok"}); err != nil {
		t.Fatal(err)
	}
	list, _ = s.ListLocalCommands()
	if len(list) != 1 || list[0].Name != "更新日志" {
		t.Fatalf("update failed: %+v", list)
	}
	if err := s.AddCommandHistory(CommandHistory{
		Source: "template", Command: "echo 123", Cwd: "D:/logs", ExitCode: 0, DurationMs: 12,
	}); err != nil {
		t.Fatal(err)
	}
	hist, err := s.ListCommandHistory(10)
	if err != nil || len(hist) != 1 || hist[0].Command != "echo 123" {
		t.Fatalf("history: %v %+v", err, hist)
	}
	if err := s.DeleteLocalCommand(list[0].ID); err != nil {
		t.Fatal(err)
	}
	list, _ = s.ListLocalCommands()
	if len(list) != 0 {
		t.Fatalf("delete failed: %+v", list)
	}
}
