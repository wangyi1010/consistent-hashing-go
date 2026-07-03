# consistent-hashing-go

Go implementation of three consistent-hashing strategies for distributed key
placement:

- `NaiveHashing`: baseline `hash(key) mod n`
- `RingHashing`: one position per node on a 64-bit hash ring
- `VirtualNodeHashing`: `k` positions per logical node to reduce load variance

This is a Go rebuild of the Python `consistent-hashing` project, with the same
core API shape and tests.

## Why this project exists

The project compares the main tradeoff:

- naive modular hashing balances well, but remaps most keys when the node count changes
- ring consistent hashing remaps only the affected arc
- virtual nodes keep the low-remapping property while improving load balance

## Quick start

```bash
go test ./...
go run ./cmd/chbench
```

## Example

```go
package main

import (
	"fmt"

	ch "github.com/wangyi1010/consistent-hashing-go/consistenthash"
)

func main() {
	ring := ch.NewRingHashing(1, 2)
	ring.OpenTutorial("a")
	ring.OpenTutorial("b")
	ring.InsertStudent("alice")

	node, _ := ring.FindStudent("alice")
	fmt.Println(node)
}
```

## Intended portfolio framing

This is a backend-oriented algorithms project: a small Go package with tests and
a benchmark CLI for comparing key-placement strategies used in caches, sharding,
and distributed storage.
