package consistenthash

import "testing"

func TestNaiveLoadBalance(t *testing.T) {
	h := NewNaiveHashing(2)
	for y := 0; y < 5; y++ {
		h.OpenTutorial(nodeID(y))
	}
	for x := 0; x < 500; x++ {
		h.InsertStudent(keyID(x))
	}
	total := 0
	for _, node := range h.Nodes() {
		total += h.Load(node)
	}
	if total != 500 {
		t.Fatalf("total load = %d, want 500", total)
	}
}

func TestNaiveFindAndRemove(t *testing.T) {
	h := NewNaiveHashing(2)
	h.OpenTutorial("0")
	h.InsertStudent("bob")
	if got, ok := h.FindStudent("bob"); !ok || got != "0" {
		t.Fatalf("FindStudent(bob) = %q, %v; want 0, true", got, ok)
	}
	h.RemoveStudent("bob")
	if _, ok := h.FindStudent("bob"); ok {
		t.Fatal("bob should have been removed")
	}
	if h.Load("0") != 0 {
		t.Fatalf("load after remove = %d, want 0", h.Load("0"))
	}
}

func TestNaiveOpenTutorialReassignsMany(t *testing.T) {
	h := NewNaiveHashing(5)
	for y := 0; y < 4; y++ {
		h.OpenTutorial(nodeID(y))
	}
	for x := 0; x < 1000; x++ {
		h.InsertStudent(keyID(x))
	}
	moved := h.OpenTutorial("99")
	if moved <= 500 {
		t.Fatalf("moved = %d, want > 500", moved)
	}
}

func TestNaiveCloseTutorial(t *testing.T) {
	h := NewNaiveHashing(2)
	for y := 0; y < 3; y++ {
		h.OpenTutorial(nodeID(y))
	}
	for x := 0; x < 300; x++ {
		h.InsertStudent(keyID(x))
	}
	moved := h.CloseTutorial("1")
	if moved == 0 {
		t.Fatal("close should move some students")
	}
	total := 0
	for _, node := range h.Nodes() {
		total += h.Load(node)
	}
	if total != 300 {
		t.Fatalf("total load = %d, want 300", total)
	}
}
