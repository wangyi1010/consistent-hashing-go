package consistenthash

import (
	"math"
	"testing"
)

func buildVNode(k, n, m int) *VirtualNodeHashing {
	h := MustVirtualNodeHashing(k, 1, 2)
	for y := 0; y < n; y++ {
		h.OpenTutorial(nodeID(y))
	}
	for x := 0; x < m; x++ {
		h.InsertStudent(keyID(x))
	}
	return h
}

func TestVirtualNodesAllEnrolled(t *testing.T) {
	h := buildVNode(50, 5, 1000)
	total := 0
	for _, node := range h.Nodes() {
		total += h.Load(node)
	}
	if total != 1000 {
		t.Fatalf("total = %d, want 1000", total)
	}
}

func TestVirtualNodesFindStudent(t *testing.T) {
	h := buildVNode(50, 5, 1000)
	nodes := setOf(h.Nodes())
	for x := 0; x < 1000; x++ {
		node, ok := h.FindStudent(keyID(x))
		if !ok {
			t.Fatalf("key %d missing", x)
		}
		if _, ok := nodes[node]; !ok {
			t.Fatalf("key %d assigned to non-node %q", x, node)
		}
	}
}

func TestVirtualNodesVarianceLowerThanRing(t *testing.T) {
	n, m := 10, 5000
	ring := NewRingHashing(1, 2)
	vnode := MustVirtualNodeHashing(150, 1, 2)
	for y := 0; y < n; y++ {
		ring.OpenTutorial(nodeID(y))
		vnode.OpenTutorial(nodeID(y))
	}
	for x := 0; x < m; x++ {
		ring.InsertStudent(keyID(x))
		vnode.InsertStudent(keyID(x))
	}
	if coefficientOfVariation(ringLoads(ring)) <= coefficientOfVariation(vnodeLoads(vnode)) {
		t.Fatalf("virtual-node load variation should be lower than ring hashing")
	}
}

func TestVirtualNodesOpenAndClose(t *testing.T) {
	h := buildVNode(50, 5, 1000)
	if moved := h.OpenTutorial("99"); moved >= 500 {
		t.Fatalf("open moved %d, want < 500", moved)
	}
	total := 0
	for _, node := range h.Nodes() {
		total += h.Load(node)
	}
	if total != 1000 {
		t.Fatalf("total after open = %d, want 1000", total)
	}

	load := h.Load("2")
	moved := h.CloseTutorial("2")
	if moved != load {
		t.Fatalf("close moved %d, want previous load %d", moved, load)
	}
	total = 0
	for _, node := range h.Nodes() {
		total += h.Load(node)
	}
	if total != 1000 {
		t.Fatalf("total after close = %d, want 1000", total)
	}
}

func TestVirtualNodesKOneMatchesRing(t *testing.T) {
	n, m := 5, 200
	ring := NewRingHashing(3, 4)
	vnode := MustVirtualNodeHashing(1, 3, 4)
	for y := 0; y < n; y++ {
		ring.OpenTutorial(nodeID(y))
		vnode.OpenTutorial(nodeID(y))
	}
	for x := 0; x < m; x++ {
		ring.InsertStudent(keyID(x))
		vnode.InsertStudent(keyID(x))
	}
	for x := 0; x < m; x++ {
		ringNode, _ := ring.FindStudent(keyID(x))
		vnodeNode, _ := vnode.FindStudent(keyID(x))
		if ringNode != vnodeNode {
			t.Fatalf("key %d: ring=%q vnode=%q", x, ringNode, vnodeNode)
		}
	}
}

func TestVirtualNodesRejectBadK(t *testing.T) {
	if _, err := NewVirtualNodeHashing(0, 1, 2); err == nil {
		t.Fatal("expected error for k=0")
	}
}

func ringLoads(h *RingHashing) []float64 {
	var loads []float64
	for _, node := range h.Nodes() {
		loads = append(loads, float64(h.Load(node)))
	}
	return loads
}

func vnodeLoads(h *VirtualNodeHashing) []float64 {
	var loads []float64
	for _, node := range h.Nodes() {
		loads = append(loads, float64(h.Load(node)))
	}
	return loads
}

func coefficientOfVariation(values []float64) float64 {
	mean := 0.0
	for _, value := range values {
		mean += value
	}
	mean /= float64(len(values))
	variance := 0.0
	for _, value := range values {
		diff := value - mean
		variance += diff * diff
	}
	variance /= float64(len(values) - 1)
	return math.Sqrt(variance) / mean
}
