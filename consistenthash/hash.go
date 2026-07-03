package consistenthash

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

func hash64(seed uint64, value any) uint64 {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%#v", seed, value)))
	return binary.BigEndian.Uint64(sum[:8])
}
