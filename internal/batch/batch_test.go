package batch

import (
	"context"
	"errors"
	"testing"

	"flowdeck/internal/store"
)

func newStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestRunSequentialAndPersist(t *testing.T) {
	st := newStore(t)
	calls := 0
	id, items, err := Run(context.Background(), st, []string{"a", "b"}, Options{
		OrgID: "o1", Kind: "run_matrix", Title: "t",
		Exec: func(ctx context.Context, idx int) (int64, string, error) { calls++; return int64(100 + idx), "ok", nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(items) != 2 || items[1].Status != "success" || items[1].RunID != 101 {
		t.Fatalf("calls=%d items=%+v", calls, items)
	}
	batches, _ := st.ListBatches(5)
	if len(batches) != 1 || batches[0].ID != id || batches[0].Status != "done" || len(batches[0].Items) != 2 {
		t.Fatalf("batch=%+v", batches)
	}
}

func TestRunStopOnErrorAndAbort(t *testing.T) {
	st := newStore(t)
	_, items, _ := Run(context.Background(), st, []string{"a", "b", "c"}, Options{
		OrgID: "o1", Kind: "run_matrix", Title: "t", StopOnError: true,
		Exec: func(ctx context.Context, idx int) (int64, string, error) {
			if idx == 0 {
				return 0, "", errors.New("boom")
			}
			return 1, "ok", nil
		},
	})
	if items[0].Status != "failed" || items[0].Message != "boom" || items[1].Status != "skipped" || items[2].Status != "skipped" {
		t.Fatalf("items=%+v", items)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, items2, _ := Run(ctx, st, []string{"x", "y"}, Options{OrgID: "o1", Kind: "stop", Title: "t", Exec: func(ctx context.Context, idx int) (int64, string, error) { return 1, "", nil }})
	if items2[0].Status != "skipped" || items2[1].Status != "skipped" {
		t.Fatalf("abort items=%+v", items2)
	}
}
