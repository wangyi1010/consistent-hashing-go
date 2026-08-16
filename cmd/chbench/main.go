// Command chbench compares remapping and load balance across the package's
// three key-placement strategies.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	ch "github.com/wangyi1010/consistent-hashing-go/consistenthash"
)

type config struct {
	nodes    int
	keys     int
	nodeSeed uint64
	keySeed  uint64
	replicas []int
}

type tableRow struct {
	name       string
	addMove    int
	removeMove int
	maxLoad    int
	stddev     float64
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "chbench:", err)
		os.Exit(2)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("chbench", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	nodes := fs.Int("nodes", 10, "number of physical nodes")
	keys := fs.Int("keys", 2000, "number of keys")
	nodeSeed := fs.Uint64("node-seed", 1, "node-position hash seed")
	keySeed := fs.Uint64("key-seed", 2, "key-position hash seed")
	replicaList := fs.String("replicas", "50,150", "comma-separated virtual-node counts")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	replicas, err := parseReplicas(*replicaList)
	if err != nil {
		return err
	}
	cfg := config{*nodes, *keys, *nodeSeed, *keySeed, replicas}
	if cfg.nodes < 2 {
		return errors.New("nodes must be at least 2")
	}
	if cfg.keys < 1 {
		return errors.New("keys must be positive")
	}

	rows := []tableRow{
		measure("naive", func() ch.Hashing { return ch.NewNaiveHashing(cfg.keySeed) }, cfg),
		measure("ring", func() ch.Hashing { return ch.NewRingHashing(cfg.nodeSeed, cfg.keySeed) }, cfg),
	}
	for _, k := range cfg.replicas {
		name := fmt.Sprintf("vnode k=%d", k)
		rows = append(rows, measure(name, func() ch.Hashing {
			return ch.MustVirtualNodeHashing(k, cfg.nodeSeed, cfg.keySeed)
		}, cfg))
	}

	fmt.Fprintf(out, "keys=%d, nodes=%d, node_seed=%d, key_seed=%d\n\n",
		cfg.keys, cfg.nodes, cfg.nodeSeed, cfg.keySeed)
	fmt.Fprintf(out, "%-18s %10s %10s %10s %10s\n",
		"implementation", "add", "remove", "max_load", "stddev")
	fmt.Fprintln(out, "----------------------------------------------------------------")
	for _, row := range rows {
		fmt.Fprintf(out, "%-18s %10d %10d %10d %10.2f\n",
			row.name, row.addMove, row.removeMove, row.maxLoad, row.stddev)
	}
	return nil
}

func parseReplicas(value string) ([]int, error) {
	parts := strings.Split(value, ",")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		k, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || k < 1 {
			return nil, fmt.Errorf("invalid replica count %q", part)
		}
		out = append(out, k)
	}
	if len(out) == 0 {
		return nil, errors.New("at least one replica count is required")
	}
	return out, nil
}

func measure(name string, factory func() ch.Hashing, cfg config) tableRow {
	baseline := factory()
	fill(baseline, cfg.nodes, cfg.keys)
	loads := loadsOf(baseline.Nodes(), baseline.Load)
	addMoved := baseline.AddNode("new")

	removal := factory()
	fill(removal, cfg.nodes, cfg.keys)
	removeMoved := removal.RemoveNode("0")

	return tableRow{name, addMoved, removeMoved, max(loads), stddev(loads)}
}

func fill(h ch.Hashing, nodes, keys int) {
	for i := 0; i < nodes; i++ {
		h.AddNode(fmt.Sprintf("%d", i))
	}
	for i := 0; i < keys; i++ {
		h.Set(fmt.Sprintf("%d", i))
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
