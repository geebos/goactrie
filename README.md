# goactrie

[![Go Reference](https://pkg.go.dev/badge/github.com/geebos/goactrie.svg)](https://pkg.go.dev/github.com/geebos/goactrie)

Generic [Aho–Corasick](https://en.wikipedia.org/wiki/Aho%E2%80%93Corasick_algorithm) string matching in Go. Associate arbitrary typed data with patterns and retrieve it on match.

## Install

```sh
go get github.com/geebos/goactrie
```

## Usage

```go
package main

import (
    "fmt"
    "github.com/geebos/goactrie"
)

func main() {
    t := actrie.New[string]()
    t.Add([]rune("he"), "pronoun")
    t.Add([]rune("she"), "pronoun")
    t.Add([]rune("his"), "possessive")
    t.Build()

    for _, h := range t.Search([]rune("she said his name")) {
        fmt.Printf("%s [%d:%d] %v\n", string([]rune("she said his name")[h.Start:h.End]), h.Start, h.End, h.Data)
    }
    // she [0:3] [pronoun]
    // he [1:3] [pronoun]
    // his [9:12] [possessive]
}
```

## API

```go
// Create a new automaton.
func New[T any]() *ACTrie[T]

// Add a pattern with optional associated data. Duplicate patterns
// accumulate data. Safe to call after Build — new nodes get failure
// links computed inline.
func (t *ACTrie[T]) Add(pattern []rune, data ...T)

// Build failure links. Called automatically by Search if needed.
// Re-call after runtime Add for full failure-chain correctness.
func (t *ACTrie[T]) Build()

// Search returns all pattern matches. Start is inclusive, End is
// exclusive (both in rune offsets). Overlapping and nested patterns
// are all reported.
func (t *ACTrie[T]) Search(text []rune) []Hit[T]
```

### Types

```go
type Hit[T any] struct {
    Start int // inclusive rune offset
    End   int // exclusive rune offset
    Data  []T // data associated with matched pattern
}
```

### Runtime add

Patterns can be added after `Build()`. New nodes get failure links computed inline. For full correctness (existing failure chains won't point into newly added branches) call `Build()` again after adding.

## License

MIT
