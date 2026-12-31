package main

import (
	"path/filepath"
	"testing"
	"time"

	"flowdeck/internal/store"
)

func TestRunCommandDangerousConfirm(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := &App{db: db}

	res, err := a.RunCommand(RunCommandRequest{Command: "rm -rf /"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Dangerous || !res.RequiresConfirm || res.RunID != "" {
		t.Fatalf("expected blocked dangerous command, got %+v", res)
	}
	hist, err := a.ListCommandHistory(10)
	if err != nil || len(hist) != 0 {
		t.Fatalf("blocked command should not be recorded: %v %+v", err, hist)
	}

	if err := a.SaveCommand(LocalCommand{Name: "回显", Command: "echo $PIPELINE_ID", ShowInRun: true}); err != nil {
		t.Fatal(err)
	}
	list, err := a.ListCommands()
	if err != nil || len(list) != 1 {
		t.Fatalf("save command: %v %+v", err, list)
	}
	run, err := a.RunCommand(RunCommandRequest{
		CommandID: list[0].ID, Command: list[0].Command,
		Variables: map[string]string{"PIPELINE_ID": "42"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if run.RunID == "" || run.Command != "echo 42" || run.Dangerous {
		t.Fatalf("unexpected run: %+v", run)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		hist, _ = a.ListCommandHistory(10)
		if len(hist) > 0 {
			if hist[0].Source != "template" || hist[0].Command != "echo 42" {
				t.Fatalf("unexpected history: %+v", hist[0])
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("command history not recorded")
}
