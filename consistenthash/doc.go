// Package consistenthash provides deterministic in-memory key placement using
// modular hashing, a single-token hash ring, or a hash ring with virtual nodes.
//
// All implementations expose the same operations through Hashing. AddNode and
// RemoveNode return the number of existing keys whose assignment changed.
// Implementations are not safe for concurrent mutation.
package consistenthash

// Hashing is the common key-placement API implemented by all three strategies.
type Hashing interface {
	AddNode(node string) int
	RemoveNode(node string) int
	Set(key string)
	Get(key string) (node string, ok bool)
	Delete(key string)
	Load(node string) int
	Nodes() []string
	NodeCount() int
}

var (
	_ Hashing = (*NaiveHashing)(nil)
	_ Hashing = (*RingHashing)(nil)
	_ Hashing = (*VirtualNodeHashing)(nil)
)
