package consistenthash

// OpenTutorial is a deprecated alias for AddNode.
// Deprecated: use AddNode.
func (h *NaiveHashing) OpenTutorial(node string) int { return h.AddNode(node) }

// CloseTutorial is a deprecated alias for RemoveNode.
// Deprecated: use RemoveNode.
func (h *NaiveHashing) CloseTutorial(node string) int { return h.RemoveNode(node) }

// InsertStudent is a deprecated alias for Set.
// Deprecated: use Set.
func (h *NaiveHashing) InsertStudent(key string) { h.Set(key) }

// FindStudent is a deprecated alias for Get.
// Deprecated: use Get.
func (h *NaiveHashing) FindStudent(key string) (string, bool) { return h.Get(key) }

// RemoveStudent is a deprecated alias for Delete.
// Deprecated: use Delete.
func (h *NaiveHashing) RemoveStudent(key string) { h.Delete(key) }

// OpenTutorial is a deprecated alias for AddNode.
// Deprecated: use AddNode.
func (h *RingHashing) OpenTutorial(node string) int { return h.AddNode(node) }

// CloseTutorial is a deprecated alias for RemoveNode.
// Deprecated: use RemoveNode.
func (h *RingHashing) CloseTutorial(node string) int { return h.RemoveNode(node) }

// InsertStudent is a deprecated alias for Set.
// Deprecated: use Set.
func (h *RingHashing) InsertStudent(key string) { h.Set(key) }

// FindStudent is a deprecated alias for Get.
// Deprecated: use Get.
func (h *RingHashing) FindStudent(key string) (string, bool) { return h.Get(key) }

// RemoveStudent is a deprecated alias for Delete.
// Deprecated: use Delete.
func (h *RingHashing) RemoveStudent(key string) { h.Delete(key) }

// OpenTutorial is a deprecated alias for AddNode.
// Deprecated: use AddNode.
func (h *VirtualNodeHashing) OpenTutorial(node string) int { return h.AddNode(node) }

// CloseTutorial is a deprecated alias for RemoveNode.
// Deprecated: use RemoveNode.
func (h *VirtualNodeHashing) CloseTutorial(node string) int { return h.RemoveNode(node) }

// InsertStudent is a deprecated alias for Set.
// Deprecated: use Set.
func (h *VirtualNodeHashing) InsertStudent(key string) { h.Set(key) }

// FindStudent is a deprecated alias for Get.
// Deprecated: use Get.
func (h *VirtualNodeHashing) FindStudent(key string) (string, bool) { return h.Get(key) }

// RemoveStudent is a deprecated alias for Delete.
// Deprecated: use Delete.
func (h *VirtualNodeHashing) RemoveStudent(key string) { h.Delete(key) }
