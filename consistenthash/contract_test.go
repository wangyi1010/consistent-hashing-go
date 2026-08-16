package consistenthash

import "testing"

func TestImplementationsShareBehavioralContract(t *testing.T) {
	factories := map[string]func() Hashing{
		"naive":         func() Hashing { return NewNaiveHashing(2) },
		"ring":          func() Hashing { return NewRingHashing(1, 2) },
		"virtual nodes": func() Hashing { return MustVirtualNodeHashing(50, 1, 2) },
	}
	for name, factory := range factories {
		t.Run(name, func(t *testing.T) {
			h := factory()
			h.Set("ignored-without-node")
			if _, ok := h.Get("ignored-without-node"); ok {
				t.Fatal("Set without nodes must be ignored")
			}

			if moved := h.AddNode("a"); moved != 0 {
				t.Fatalf("first AddNode moved %d keys", moved)
			}
			if moved := h.AddNode("a"); moved != 0 || h.NodeCount() != 1 {
				t.Fatalf("duplicate AddNode: moved=%d nodes=%d", moved, h.NodeCount())
			}

			h.Set("key")
			h.Set("key")
			if h.Load("a") != 1 {
				t.Fatalf("duplicate Set produced load %d, want 1", h.Load("a"))
			}
			if moved := h.RemoveNode("missing"); moved != 0 {
				t.Fatalf("removing missing node moved %d keys", moved)
			}
			if moved := h.RemoveNode("a"); moved != 1 {
				t.Fatalf("removing final node moved/dropped %d keys, want 1", moved)
			}
			if _, ok := h.Get("key"); ok {
				t.Fatal("key remained assigned after removing final node")
			}
		})
	}
}

func TestDeprecatedAliasesRemainCompatible(t *testing.T) {
	h := NewRingHashing(1, 2)
	h.OpenTutorial("node")
	h.InsertStudent("key")
	if node, ok := h.FindStudent("key"); !ok || node != "node" {
		t.Fatalf("FindStudent returned %q, %v", node, ok)
	}
	h.RemoveStudent("key")
	if moved := h.CloseTutorial("node"); moved != 0 {
		t.Fatalf("CloseTutorial moved %d keys, want 0", moved)
	}
}
