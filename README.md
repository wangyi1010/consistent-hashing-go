# consistent-hashing-go

[![CI](https://github.com/wangyi1010/consistent-hashing-go/actions/workflows/ci.yml/badge.svg)](https://github.com/wangyi1010/consistent-hashing-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/wangyi1010/consistent-hashing-go.svg)](https://pkg.go.dev/github.com/wangyi1010/consistent-hashing-go/consistenthash)

A deterministic Go implementation of three key-placement strategies used in
caches, sharded storage, and distributed systems:

- **Naive hashing:** `hash(key) mod n`
- **Ring hashing:** one token per physical node on a 64-bit hash ring
- **Virtual-node hashing:** multiple tokens per physical node to reduce load variance

The package keeps assigned keys in memory so membership changes can report the
exact number of keys moved. It is intended for learning, measurement, and small
simulations rather than as a networked production service.

## Quick start

Requires Go 1.22 or newer.

```bash
go test ./...
go run ./cmd/chbench
```

## Measured tradeoff

The committed benchmark is deterministic. It places 2,000 keys on 10 physical
nodes using node seed 1 and key seed 2. Addition and removal are measured from
separate, identical 10-node baselines. `max_load` and `stddev` describe the
baseline before either membership change.

| Strategy | Keys moved after adding one node | Keys moved after removing node `0` | Maximum load | Load standard deviation |
|---|---:|---:|---:|---:|
| Naive | 1,833 | 1,785 | 222 | 11.87 |
| Ring, one token | 116 | 276 | 553 | 160.44 |
| Virtual nodes, 50 tokens/node | 230 | 180 | 235 | 20.25 |
| Virtual nodes, 150 tokens/node | 183 | 209 | 242 | 23.84 |

The result shows the expected tradeoff:

- Naive hashing balances this input well but remaps most keys after either
  membership change.
- A one-token ring limits remapping to the affected arc, but random arc lengths
  create severe load imbalance.
- Virtual nodes preserve localized remapping while bringing the load spread
  close to the naive baseline. More tokens improve concentration in expectation;
  one deterministic run need not improve monotonically at every token count.

Reproduce the table or vary the experiment:

```bash
go run ./cmd/chbench
go run ./cmd/chbench -nodes=20 -keys=100000 -replicas=50,150,500
go run ./cmd/chbench -node-seed=7 -key-seed=11
```

Run `go run ./cmd/chbench -h` to list all flags.

## Package API

All strategies implement `consistenthash.Hashing`:

```go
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
```

`AddNode` and `RemoveNode` return the number of existing keys whose assignment
changed. Constructors accept explicit seeds, making placement reproducible.

```go
package main

import (
    "fmt"

    ch "github.com/wangyi1010/consistent-hashing-go/consistenthash"
)

func main() {
    ring := ch.MustVirtualNodeHashing(150, 1, 2)
    ring.AddNode("cache-a")
    ring.AddNode("cache-b")
    ring.Set("customer:42")

    node, ok := ring.Get("customer:42")
    fmt.Println(node, ok)
}
```

The earlier coursework-shaped method names remain as deprecated aliases for
source compatibility. New code should use the generic API above.

## Strategy comparison

| Property | Naive | One-token ring | Virtual nodes |
|---|---|---|---|
| Select a node for a new key | Constant time | Logarithmic ring search | Logarithmic ring search |
| Look up a stored assignment | Constant time | Constant time | Constant time |
| Add/remove locality | Poor | Good | Good |
| Typical load balance | Good | High variance | Improves with token count |
| Tokens per physical node | None | 1 | Configurable |
| State retained here | Key assignments | Ring and assignments | Ring and assignments |

Hashing uses SHA-256 and truncates the digest to a deterministic 64-bit
position. Separate seeds control physical-node and key positions.

## Behavioral contract

- Adding an existing node or setting an existing key is idempotent.
- Setting a key while no nodes exist is a no-op.
- Removing a missing node or deleting a missing key is a no-op.
- Removing the final node drops all key assignments.
- `Nodes` returns a copy; callers cannot mutate internal membership.
- Instances are not safe for concurrent mutation. Synchronization belongs to
  the caller.
- Hash collisions are theoretically possible because positions are 64-bit.

## Verification

```bash
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
```

Tests cover assignment validity, load conservation, insertion and deletion,
membership changes, empty and missing operations, invalid virtual-node counts,
the equivalence between one virtual token and the one-token ring, comparative
remapping and variance behavior, CLI output, and invalid CLI arguments.
GitHub Actions runs formatting, tests, vet, the race detector, and a benchmark
smoke test.

## Repository layout

```text
consistenthash/       reusable package and tests
cmd/chbench/          deterministic comparison CLI and tests
.github/workflows/    CI configuration
```

## License

MIT. See [`LICENSE`](LICENSE).
