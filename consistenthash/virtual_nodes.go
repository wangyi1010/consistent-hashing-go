package consistenthash

import (
	"fmt"
	"sort"
)

type virtualEntry struct {
	pos     uint64
	node    string
	replica int
}

// VirtualNodeHashing assigns keys using multiple ring tokens per physical node.
type VirtualNodeHashing struct {
	k        int
	nodeSeed uint64
	keySeed  uint64
	ring     []virtualEntry
	nodes    map[string]struct{}
	nodeKeys map[string][]keyEntry
	enrolled map[string]string
	keyPos   map[string]uint64
}

// NewVirtualNodeHashing returns an empty ring with k tokens per physical node.
func NewVirtualNodeHashing(k int, nodeSeed, keySeed uint64) (*VirtualNodeHashing, error) {
	if k < 1 {
		return nil, fmt.Errorf("k must be >= 1, got %d", k)
	}
	return &VirtualNodeHashing{
		k:        k,
		nodeSeed: nodeSeed,
		keySeed:  keySeed,
		nodes:    make(map[string]struct{}),
		nodeKeys: make(map[string][]keyEntry),
		enrolled: make(map[string]string),
		keyPos:   make(map[string]uint64),
	}, nil
}

// MustVirtualNodeHashing is NewVirtualNodeHashing but panics on invalid k.
func MustVirtualNodeHashing(k int, nodeSeed, keySeed uint64) *VirtualNodeHashing {
	h, err := NewVirtualNodeHashing(k, nodeSeed, keySeed)
	if err != nil {
		panic(err)
	}
	return h
}

func (h *VirtualNodeHashing) vpos(node string, replica int) uint64 {
	if replica == 0 {
		return hash64(h.nodeSeed, node)
	}
	return hash64(h.nodeSeed, fmt.Sprintf("%s:%d", node, replica))
}

func (h *VirtualNodeHashing) keyPosition(key string) uint64 {
	return hash64(h.keySeed, key)
}

func virtualSearch(ring []virtualEntry, pos uint64) int {
	return sort.Search(len(ring), func(i int) bool { return ring[i].pos >= pos })
}

func (h *VirtualNodeHashing) successor(pos uint64) string {
	i := virtualSearch(h.ring, pos)
	if i == len(h.ring) {
		i = 0
	}
	return h.ring[i].node
}

// Get returns the physical node currently assigned to key.
func (h *VirtualNodeHashing) Get(key string) (string, bool) {
	node, ok := h.enrolled[key]
	return node, ok
}

// Load returns the number of keys assigned to a physical node.
func (h *VirtualNodeHashing) Load(node string) int {
	return len(h.nodeKeys[node])
}

// Set inserts key if it is not already present and at least one node exists.
func (h *VirtualNodeHashing) Set(key string) {
	if _, ok := h.enrolled[key]; ok || len(h.ring) == 0 {
		return
	}
	kp := h.keyPosition(key)
	node := h.successor(kp)
	h.keyPos[key] = kp
	h.enrolled[key] = node
	h.nodeKeys[node] = insertKey(h.nodeKeys[node], keyEntry{pos: kp, key: key})
}

// Delete removes key. It is a no-op when key is absent.
func (h *VirtualNodeHashing) Delete(key string) {
	node, ok := h.enrolled[key]
	if !ok {
		return
	}
	kp := h.keyPos[key]
	delete(h.enrolled, key)
	delete(h.keyPos, key)
	keys := h.nodeKeys[node]
	i := keySearch(keys, kp)
	if i < len(keys) && keys[i].pos == kp && keys[i].key == key {
		h.nodeKeys[node] = append(keys[:i], keys[i+1:]...)
	}
}

// AddNode adds k ring tokens and returns the number of keys reassigned.
func (h *VirtualNodeHashing) AddNode(node string) int {
	if _, ok := h.nodes[node]; ok {
		return 0
	}
	h.nodes[node] = struct{}{}
	h.nodeKeys[node] = nil
	totalMoved := 0
	for r := 0; r < h.k; r++ {
		yp := h.vpos(node, r)
		if len(h.ring) == 0 {
			h.ring = append(h.ring, virtualEntry{pos: yp, node: node, replica: r})
			continue
		}
		ins := virtualSearch(h.ring, yp)
		prev := h.ring[(ins-1+len(h.ring))%len(h.ring)].pos
		succ := h.ring[ins%len(h.ring)].node
		h.ring = append(h.ring, virtualEntry{})
		copy(h.ring[ins+1:], h.ring[ins:])
		h.ring[ins] = virtualEntry{pos: yp, node: node, replica: r}
		totalMoved += h.claimArc(node, succ, prev, yp)
	}
	return totalMoved
}

func (h *VirtualNodeHashing) claimArc(newNode, oldNode string, prev, end uint64) int {
	keys := h.nodeKeys[oldNode]
	var moved []keyEntry
	var remain []keyEntry
	for _, entry := range keys {
		inArc := false
		if prev < end {
			inArc = entry.pos > prev && entry.pos <= end
		} else {
			inArc = entry.pos > prev || entry.pos <= end
		}
		if inArc {
			moved = append(moved, entry)
		} else {
			remain = append(remain, entry)
		}
	}
	h.nodeKeys[oldNode] = remain
	for _, entry := range moved {
		h.nodeKeys[newNode] = insertKey(h.nodeKeys[newNode], entry)
		h.enrolled[entry.key] = newNode
	}
	return len(moved)
}

// RemoveNode removes all of node's tokens and returns keys reassigned or dropped.
func (h *VirtualNodeHashing) RemoveNode(node string) int {
	if _, ok := h.nodes[node]; !ok {
		return 0
	}
	delete(h.nodes, node)
	h.ring = filterVirtualEntries(h.ring, node)
	keys := h.nodeKeys[node]
	delete(h.nodeKeys, node)
	if len(keys) == 0 {
		return 0
	}
	if len(h.ring) == 0 {
		for _, entry := range keys {
			delete(h.enrolled, entry.key)
			delete(h.keyPos, entry.key)
		}
		return len(keys)
	}
	for _, entry := range keys {
		succ := h.successor(entry.pos)
		h.nodeKeys[succ] = insertKey(h.nodeKeys[succ], entry)
		h.enrolled[entry.key] = succ
	}
	return len(keys)
}

func filterVirtualEntries(ring []virtualEntry, node string) []virtualEntry {
	out := ring[:0]
	for _, entry := range ring {
		if entry.node != node {
			out = append(out, entry)
		}
	}
	return out
}

// Nodes returns the physical node identifiers in lexical order.
func (h *VirtualNodeHashing) Nodes() []string {
	out := make([]string, 0, len(h.nodes))
	for node := range h.nodes {
		out = append(out, node)
	}
	sort.Strings(out)
	return out
}

// NodeCount returns the number of physical nodes.
func (h *VirtualNodeHashing) NodeCount() int {
	return len(h.nodes)
}
