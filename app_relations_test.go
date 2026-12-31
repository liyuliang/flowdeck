package main

import "testing"

func TestDetectCycles(t *testing.T) {
	nodes := []int64{1, 2, 3, 4}
	edges := []RelationEdge{
		{From: 1, To: 2, Type: "trigger"},
		{From: 2, To: 3, Type: "artifact"},
		{From: 3, To: 1, Type: "runtime"},
		{From: 3, To: 4, Type: "trigger"},
	}
	cycles, cyc := detectCycles(nodes, edges)
	if len(cycles) == 0 {
		t.Fatal("expected cycle")
	}
	for _, id := range []int64{1, 2, 3} {
		if !cyc[id] {
			t.Errorf("node %d should be in cycle", id)
		}
	}
	if cyc[4] {
		t.Error("node 4 should not be in cycle")
	}
}
