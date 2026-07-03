package main

import (
	"fmt"
	"math"
	"sort"

	ch "github.com/wangyi1010/consistent-hashing-go/consistenthash"
)

type tableRow struct {
	name      string
	openMove  int
	closeMove int
	maxLoad   int
	stddev    float64
}

func main() {
	const nodes = 10
	const students = 2000

	rows := []tableRow{
		measureNaive(nodes, students),
		measureRing(nodes, students),
		measureVNode(50, nodes, students),
		measureVNode(150, nodes, students),
	}

	fmt.Printf("m=%d students, n=%d nodes\n\n", students, nodes)
	fmt.Printf("%-18s %10s %10s %10s %10s\n", "implementation", "open", "close", "max_load", "stddev")
	fmt.Println("----------------------------------------------------------------")
	for _, row := range rows {
		fmt.Printf("%-18s %10d %10d %10d %10.2f\n",
			row.name, row.openMove, row.closeMove, row.maxLoad, row.stddev)
	}
}

func measureNaive(nodes, students int) tableRow {
	h := ch.NewNaiveHashing(2)
	fillNaive(h, nodes, students)
	openMoved := h.OpenTutorial("new")
	closeMoved := h.CloseTutorial("0")
	loads := loadsOf(h.Nodes(), h.Load)
	return tableRow{"naive", openMoved, closeMoved, max(loads), stddev(loads)}
}

func measureRing(nodes, students int) tableRow {
	h := ch.NewRingHashing(1, 2)
	fillRing(h, nodes, students)
	openMoved := h.OpenTutorial("new")
	closeMoved := h.CloseTutorial("0")
	loads := loadsOf(h.Nodes(), h.Load)
	return tableRow{"ring", openMoved, closeMoved, max(loads), stddev(loads)}
}

func measureVNode(k, nodes, students int) tableRow {
	h := ch.MustVirtualNodeHashing(k, 1, 2)
	fillVNode(h, nodes, students)
	openMoved := h.OpenTutorial("new")
	closeMoved := h.CloseTutorial("0")
	loads := loadsOf(h.Nodes(), h.Load)
	return tableRow{fmt.Sprintf("vnode k=%d", k), openMoved, closeMoved, max(loads), stddev(loads)}
}

func fillNaive(h *ch.NaiveHashing, nodes, students int) {
	for i := 0; i < nodes; i++ {
		h.OpenTutorial(fmt.Sprintf("%d", i))
	}
	for i := 0; i < students; i++ {
		h.InsertStudent(fmt.Sprintf("%d", i))
	}
}

func fillRing(h *ch.RingHashing, nodes, students int) {
	for i := 0; i < nodes; i++ {
		h.OpenTutorial(fmt.Sprintf("%d", i))
	}
	for i := 0; i < students; i++ {
		h.InsertStudent(fmt.Sprintf("%d", i))
	}
}

func fillVNode(h *ch.VirtualNodeHashing, nodes, students int) {
	for i := 0; i < nodes; i++ {
		h.OpenTutorial(fmt.Sprintf("%d", i))
	}
	for i := 0; i < students; i++ {
		h.InsertStudent(fmt.Sprintf("%d", i))
	}
}

func loadsOf(nodes []string, load func(string) int) []int {
	sort.Strings(nodes)
	out := make([]int, 0, len(nodes))
	for _, node := range nodes {
		out = append(out, load(node))
	}
	return out
}

func max(values []int) int {
	m := 0
	for _, value := range values {
		if value > m {
			m = value
		}
	}
	return m
}

func stddev(values []int) float64 {
	if len(values) < 2 {
		return 0
	}
	mean := 0.0
	for _, value := range values {
		mean += float64(value)
	}
	mean /= float64(len(values))
	variance := 0.0
	for _, value := range values {
		diff := float64(value) - mean
		variance += diff * diff
	}
	return math.Sqrt(variance / float64(len(values)-1))
}
