package consistenthash

import (
	"fmt"
	"testing"
)

func nodeID(i int) string {
	return fmt.Sprintf("%d", i)
}

func keyID(i int) string {
	return fmt.Sprintf("%d", i)
}

func buildRing(n, m int) *RingHashing {
	h := NewRingHashing(1, 2)
	for y := 0; y < n; y++ {
		h.AddNode(nodeID(y))
	}
	for x := 0; x < m; x++ {
		h.Set(keyID(x))
	}
	return h
}

func TestRingFindReturnsAssignedNode(t *testing.T) {
	h := buildRing(5, 200)
	nodes := setOf(h.Nodes())
	for x := 0; x < 200; x++ {
		node, ok := h.Get(keyID(x))
		if !ok {
			t.Fatalf("key %d not enrolled", x)
		}
		if _, ok := nodes[node]; !ok {
			t.Fatalf("key %d assigned to non-node %q", x, node)
		}
	}
}

func TestRingLoadSumsToEnrolled(t *testing.T) {
	h := buildRing(5, 200)
	total := 0
	for _, node := range h.Nodes() {
		total += h.Load(node)
	}
	if total != 200 {
		t.Fatalf("total load = %d, want 200", total)
	}
}

func TestRingNotEnrolledReturnsFalse(t *testing.T) {
	h := NewRingHashing(1, 2)
	h.AddNode("0")
	if _, ok := h.Get("999"); ok {
		t.Fatal("missing key should not be found")
	}
}

func TestRingAddNodeMovesFewKeys(t *testing.T) {
	h := NewRingHashing(10, 20)
	for y := 0; y < 4; y++ {
		h.AddNode(nodeID(y))
	}
	for x := 0; x < 1000; x++ {
		h.Set(keyID(x))
	}
	moved := h.AddNode("99")
	if moved >= 500 {
		t.Fatalf("moved = %d, want < 500", moved)
	}
	total := 0
	for _, node := range h.Nodes() {
		total += h.Load(node)
	}
	if total != 1000 {
		t.Fatalf("total load = %d, want 1000", total)
	}
}

func TestRingRemoveNodeReassignsLoad(t *testing.T) {
	h := NewRingHashing(3, 4)
	for y := 0; y < 3; y++ {
		h.AddNode(nodeID(y))
	}
	for x := 0; x < 300; x++ {
		h.Set(keyID(x))
	}
	before := h.Load("1")
	moved := h.RemoveNode("1")
	if moved != before {
		t.Fatalf("moved = %d, want previous load %d", moved, before)
	}
	if h.Load("1") != 0 {
		t.Fatalf("closed node load = %d, want 0", h.Load("1"))
	}
	total := 0
	for _, node := range h.Nodes() {
		total += h.Load(node)
	}
	if total != 300 {
		t.Fatalf("total load = %d, want 300", total)
	}
}

func TestRingDelete(t *testing.T) {
	h := NewRingHashing(1, 2)
	h.AddNode("0")
	h.Set("alice")
	h.Delete("alice")
	if _, ok := h.Get("alice"); ok {
		t.Fatal("alice should have been removed")
	}
	if h.Load("0") != 0 {
		t.Fatalf("load = %d, want 0", h.Load("0"))
	}
}

func TestRingOpenCloseKeepsAssignmentsValid(t *testing.T) {
	h := NewRingHashing(7, 8)
	for y := 0; y < 4; y++ {
		h.AddNode(nodeID(y))
	}
	for x := 0; x < 400; x++ {
		h.Set(keyID(x))
	}
	h.AddNode("99")
	h.RemoveNode("99")
	nodes := setOf(h.Nodes())
	for x := 0; x < 400; x++ {
		node, ok := h.Get(keyID(x))
		if !ok {
			t.Fatalf("key %d missing", x)
		}
		if _, ok := nodes[node]; !ok {
			t.Fatalf("key %d assigned to non-node %q", x, node)
		}
	}
}

func TestRingEmptyAndMissingOperations(t *testing.T) {
	h := NewRingHashing(1, 2)
	h.Set("x")
	if _, ok := h.Get("x"); ok {
		t.Fatal("insert with no nodes should be ignored")
	}
	if moved := h.AddNode("0"); moved != 0 {
		t.Fatalf("first open moved %d, want 0", moved)
	}
	if h.NodeCount() != 1 {
		t.Fatalf("node count = %d, want 1", h.NodeCount())
	}
	if moved := h.RemoveNode("999"); moved != 0 {
		t.Fatalf("closing missing node moved %d, want 0", moved)
	}
}

func TestRingMovesLessThanNaive(t *testing.T) {
	n, m := 10, 2000
	ring := NewRingHashing(1, 2)
	naive := NewNaiveHashing(2)
	for y := 0; y < n; y++ {
		ring.AddNode(nodeID(y))
		naive.AddNode(nodeID(y))
	}
	for x := 0; x < m; x++ {
		ring.Set(keyID(x))
		naive.Set(keyID(x))
	}
	ringMoved := ring.AddNode(nodeID(n))
	naiveMoved := naive.AddNode(nodeID(n))
	if ringMoved >= naiveMoved/3 {
		t.Fatalf("ring moved %d, naive moved %d", ringMoved, naiveMoved)
	}
}

func setOf(values []string) map[string]struct{} {
	out := make(map[string]struct{}, len(values))
	for _, value := range values {
		out[value] = struct{}{}
	}
	return out
}
