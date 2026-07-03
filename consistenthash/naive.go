package consistenthash

type NaiveHashing struct {
	keySeed  uint64
	nodes    []string
	enrolled map[string]string
	loads    map[string]map[string]struct{}
}

func NewNaiveHashing(keySeed uint64) *NaiveHashing {
	return &NaiveHashing{
		keySeed:  keySeed,
		enrolled: make(map[string]string),
		loads:    make(map[string]map[string]struct{}),
	}
}

func (h *NaiveHashing) assign(key string) (string, bool) {
	if len(h.nodes) == 0 {
		return "", false
	}
	idx := int(hash64(h.keySeed, key) % uint64(len(h.nodes)))
	return h.nodes[idx], true
}

func (h *NaiveHashing) FindStudent(key string) (string, bool) {
	node, ok := h.enrolled[key]
	return node, ok
}

func (h *NaiveHashing) Load(node string) int {
	return len(h.loads[node])
}

func (h *NaiveHashing) InsertStudent(key string) {
	if _, ok := h.enrolled[key]; ok {
		return
	}
	node, ok := h.assign(key)
	if !ok {
		return
	}
	h.enrolled[key] = node
	if h.loads[node] == nil {
		h.loads[node] = make(map[string]struct{})
	}
	h.loads[node][key] = struct{}{}
}

func (h *NaiveHashing) RemoveStudent(key string) {
	node, ok := h.enrolled[key]
	if !ok {
		return
	}
	delete(h.enrolled, key)
	delete(h.loads[node], key)
}

func (h *NaiveHashing) OpenTutorial(node string) int {
	h.nodes = append(h.nodes, node)
	if h.loads[node] == nil {
		h.loads[node] = make(map[string]struct{})
	}
	return h.reassignAll()
}

func (h *NaiveHashing) CloseTutorial(node string) int {
	idx := -1
	for i, n := range h.nodes {
		if n == node {
			idx = i
			break
		}
	}
	if idx < 0 {
		return 0
	}
	h.nodes = append(h.nodes[:idx], h.nodes[idx+1:]...)
	delete(h.loads, node)
	return h.reassignAll()
}

func (h *NaiveHashing) reassignAll() int {
	moved := 0
	keys := make([]string, 0, len(h.enrolled))
	for key := range h.enrolled {
		keys = append(keys, key)
	}
	for _, key := range keys {
		old := h.enrolled[key]
		next, ok := h.assign(key)
		if !ok {
			delete(h.enrolled, key)
			moved++
			continue
		}
		if next == old {
			continue
		}
		delete(h.loads[old], key)
		if h.loads[next] == nil {
			h.loads[next] = make(map[string]struct{})
		}
		h.loads[next][key] = struct{}{}
		h.enrolled[key] = next
		moved++
	}
	return moved
}

func (h *NaiveHashing) Nodes() []string {
	out := make([]string, len(h.nodes))
	copy(out, h.nodes)
	return out
}

func (h *NaiveHashing) NodeCount() int {
	return len(h.nodes)
}
