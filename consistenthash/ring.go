package consistenthash

import "sort"

type ringEntry struct {
	pos  uint64
	node string
}

type keyEntry struct {
	pos uint64
	key string
}

// RingHashing assigns keys clockwise to one token per physical node.
type RingHashing struct {
	nodeSeed uint64
	keySeed  uint64
	ring     []ringEntry
	npos     map[string]uint64
	nodeKeys map[string][]keyEntry
	enrolled map[string]string
	keyPos   map[string]uint64
}

// NewRingHashing returns an empty single-token hash ring.
func NewRingHashing(nodeSeed, keySeed uint64) *RingHashing {
	return &RingHashing{
		nodeSeed: nodeSeed,
		keySeed:  keySeed,
		npos:     make(map[string]uint64),
		nodeKeys: make(map[string][]keyEntry),
		enrolled: make(map[string]string),
		keyPos:   make(map[string]uint64),
	}
}

func (h *RingHashing) nodePos(node string) uint64 {
	return hash64(h.nodeSeed, node)
}

func (h *RingHashing) keyPosition(key string) uint64 {
	return hash64(h.keySeed, key)
}

func ringSearch(ring []ringEntry, pos uint64) int {
	return sort.Search(len(ring), func(i int) bool { return ring[i].pos >= pos })
}

func keySearch(keys []keyEntry, pos uint64) int {
	return sort.Search(len(keys), func(i int) bool { return keys[i].pos >= pos })
}

func insertKey(keys []keyEntry, entry keyEntry) []keyEntry {
	i := keySearch(keys, entry.pos)
	keys = append(keys, keyEntry{})
	copy(keys[i+1:], keys[i:])
	keys[i] = entry
	return keys
}

func (h *RingHashing) successor(pos uint64) string {
	i := ringSearch(h.ring, pos)
	if i == len(h.ring) {
		i = 0
	}
	return h.ring[i].node
}

// Get returns the node currently assigned to key.
func (h *RingHashing) Get(key string) (string, bool) {
	node, ok := h.enrolled[key]
	return node, ok
}

// Load returns the number of keys assigned to node.
func (h *RingHashing) Load(node string) int {
	return len(h.nodeKeys[node])
}

// Set inserts key if it is not already present and at least one node exists.
func (h *RingHashing) Set(key string) {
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
func (h *RingHashing) Delete(key string) {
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

// AddNode adds one ring token and returns the number of keys reassigned.
func (h *RingHashing) AddNode(node string) int {
	if _, ok := h.npos[node]; ok {
		return 0
	}
	yp := h.nodePos(node)
	h.npos[node] = yp
	if len(h.ring) == 0 {
		h.ring = append(h.ring, ringEntry{pos: yp, node: node})
		h.nodeKeys[node] = nil
		return 0
	}

	ins := ringSearch(h.ring, yp)
	prev := h.ring[(ins-1+len(h.ring))%len(h.ring)].pos
	succ := h.ring[ins%len(h.ring)].node

	h.ring = append(h.ring, ringEntry{})
	copy(h.ring[ins+1:], h.ring[ins:])
	h.ring[ins] = ringEntry{pos: yp, node: node}

	moved := h.claimArc(node, succ, prev, yp)
	return moved
}

func (h *RingHashing) claimArc(newNode, oldNode string, prev, end uint64) int {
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

// RemoveNode removes node and returns the number of keys reassigned or dropped.
func (h *RingHashing) RemoveNode(node string) int {
	yp, ok := h.npos[node]
	if !ok {
		return 0
	}
	delete(h.npos, node)
	idx := sort.Search(len(h.ring), func(i int) bool {
		return h.ring[i].pos > yp || (h.ring[i].pos == yp && h.ring[i].node >= node)
	})
	if idx >= len(h.ring) || h.ring[idx].node != node {
		return 0
	}
	h.ring = append(h.ring[:idx], h.ring[idx+1:]...)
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
	succ := h.ring[idx%len(h.ring)].node
	for _, entry := range keys {
		h.nodeKeys[succ] = insertKey(h.nodeKeys[succ], entry)
		h.enrolled[entry.key] = succ
	}
	return len(keys)
}

// Nodes returns the physical node identifiers in lexical order.
func (h *RingHashing) Nodes() []string {
	out := make([]string, 0, len(h.npos))
	for node := range h.npos {
		out = append(out, node)
	}
	sort.Strings(out)
	return out
}

// NodeCount returns the number of physical nodes.
func (h *RingHashing) NodeCount() int {
	return len(h.npos)
}
