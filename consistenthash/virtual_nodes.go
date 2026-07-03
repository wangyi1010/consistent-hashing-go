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

func (h *VirtualNodeHashing) studentPos(key string) uint64 {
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

func (h *VirtualNodeHashing) FindStudent(key string) (string, bool) {
	node, ok := h.enrolled[key]
	return node, ok
}

func (h *VirtualNodeHashing) Load(node string) int {
	return len(h.nodeKeys[node])
}

func (h *VirtualNodeHashing) InsertStudent(key string) {
	if _, ok := h.enrolled[key]; ok || len(h.ring) == 0 {
		return
	}
	kp := h.studentPos(key)
	node := h.successor(kp)
	h.keyPos[key] = kp
	h.enrolled[key] = node
	h.nodeKeys[node] = insertKey(h.nodeKeys[node], keyEntry{pos: kp, key: key})
}

func (h *VirtualNodeHashing) RemoveStudent(key string) {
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

func (h *VirtualNodeHashing) OpenTutorial(node string) int {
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

func (h *VirtualNodeHashing) CloseTutorial(node string) int {
	if _, ok := h.nodes[node]; !ok {
		return 0
	}
	delete(h.nodes, node)
	h.ring = filterVirtualEntries(h.ring, node)
	students := h.nodeKeys[node]
	delete(h.nodeKeys, node)
	if len(students) == 0 {
		return 0
	}
	if len(h.ring) == 0 {
		for _, entry := range students {
			delete(h.enrolled, entry.key)
			delete(h.keyPos, entry.key)
		}
		return len(students)
	}
	for _, entry := range students {
		succ := h.successor(entry.pos)
		h.nodeKeys[succ] = insertKey(h.nodeKeys[succ], entry)
		h.enrolled[entry.key] = succ
	}
	return len(students)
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

func (h *VirtualNodeHashing) Nodes() []string {
	out := make([]string, 0, len(h.nodes))
	for node := range h.nodes {
		out = append(out, node)
	}
	sort.Strings(out)
	return out
}

func (h *VirtualNodeHashing) NodeCount() int {
	return len(h.nodes)
}
