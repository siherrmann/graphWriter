# graphWriter

[![Go Reference](https://pkg.go.dev/badge/github.com/siherrmann/graphWriter.svg)](https://pkg.go.dev/github.com/siherrmann/graphWriter)
[![Go Coverage](https://github.com/siherrmann/graphWriter/wiki/coverage.svg)](https://raw.githack.com/wiki/siherrmann/graphWriter/coverage.html)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://github.com/siherrmann/graphWriter/blob/main/LICENSE)

A small, LLM-friendly text language for a graph of nodes, edges and groups — plus the lexer/parser and writer that convert between it and plain Go structs.

---

# 💡 Goal of this package

The goal of graphWriter is to give a graph (nodes, edges, optional groups) one compact, deterministic string representation that's cheap to hand to a frontend or an LLM and cheap to parse back — round-tripping through the same shape every time.

Two things make it reusable across very different graphs instead of one fixed schema:

- **Nodes and edges carry a generic `Attributes` map**, not fixed fields. A call-graph's `weight`/`approximate` and an architecture diagram's `category`/`sublabel`/`path` are both just attributes — graphWriter doesn't need to know either schema, callers just read/write the keys they care about.
- **Edges are always pairwise** (`From`, `To`) — never a single edge spanning three or more nodes. A one-to-many or many-to-many relationship is simply several edges sharing an endpoint. This keeps every edge line the same fixed shape, which is both simpler to parse and far more reliable for an LLM to generate or edit than a variable-arity edge would be.

---

# 🛠️ Installation

```
go get github.com/siherrmann/graphWriter
```

---

# 🚀 Getting started

Build a graph with the fluent helpers, get back its string form with `Write`, and parse a string back into a graph with `Parse`:

```go
package main

import (
	"fmt"

	"github.com/siherrmann/graphWriter"
)

func main() {
	g := graphWriter.NewGraph("Architecture")
	graphWriter.WithSubtitle(g, "What it does")
	graphWriter.AddNode(g, "n1", map[string]string{"label": "UI", "category": "frontend"})
	graphWriter.AddNode(g, "n2", map[string]string{"label": "API", "category": "backend"})
	graphWriter.AddEdge(g, "n1", "n2", map[string]string{"label": "calls"})

	text := graphWriter.Write(*g)
	fmt.Println(text)
	// T Architecture
	// S What it does
	// N n1 category=frontend;label=UI
	// N n2 category=backend;label=API
	// E n1 n2 label=calls

	parsed, err := graphWriter.Parse(text)
	if err != nil {
		panic(err)
	}
	fmt.Println(parsed.Nodes[0].ID, parsed.Nodes[0].Attributes["label"]) // n1 UI
}
```

---

# The language

One directive per line, each starting with a single-character tag:

```
T <title>                                     -- rest of line
S <subtitle>                                  -- rest of line
A <key>=<value>                               -- graph-level attribute, repeatable
G <id> <parent-or-"-"> <label>                -- label is rest of line
N <id> [<key>=<value>;<key>=<value>...]       -- attribute list, omitted if empty
M <node-id> [<key>=<value>;<key>=<value>...]  -- metadata for an already-declared node
D <id> <description>                          -- description of a declared node or group, rest of line;
                                                 a newline is written \n, a backslash \\
E <from> <to> [<key>=<value>;<key>=<value>...]
```

- `-` is the empty/absent sentinel (e.g. a group with no parent).
- Blank lines and unrecognized leading tags are skipped rather than erroring.
- A malformed line (a required field missing, an attribute with no `=`) is collected as part of `Parse`'s returned error, but parsing continues — the returned `model.Graph` still carries everything that _did_ parse.
- `Write` always emits `T`, `S`, then `A`s, `G`s, `N`s, `D`s, `M`s, `E`s, in that order, with every attribute/metadata map in sorted-key order — the same graph always produces byte-identical output.
- `M` sets entries in a `Node`'s `Metadata` map, a second map kept deliberately apart from `Attributes` — see "Metadata vs. Attributes" below. An `M` line for a node ID that isn't (yet) declared is a parse error.

---

# Descriptions

A node's or group's `Description` is prose about it, possibly several lines and free to contain `;`. It has its own `D` directive because an attribute value cannot: attribute lists split on `;` and end at a newline. `Write` escapes a newline as `\n` and a backslash as `\\`, so a document stays one directive per line, and `Parse` undoes it.

```go
graphWriter.AddDescription(g, "n1", "The UI.\nOwns rendering, not state.")
```

```
N n1 category=frontend
D n1 The UI.\nOwns rendering, not state.
```

# One-to-many / many-to-many

There's no hyperedge syntax. A node with many outgoing relationships is just several `E` lines sharing a `From`:

```
E a b
E a c
E a d
```

and a many-to-many relationship is just the cross product of those, one line per pair.

---

# Metadata vs. Attributes

A `Node`'s `Attributes` are whatever fixed schema a caller's converter owns (`category`, `weight`, `kind`, ...) — the fields something downstream actually reads by name. `Metadata` is a second, separate map for the opposite case: opaque, schema-less data nobody but a human or an LLM interprets — a user's edit, a scratch note, a confidence hint. graphWriter never reads or validates `Metadata`; it only carries it through `Parse`/`Write` untouched. Keeping the two apart avoids a real risk once both exist on the same graph: a caller's own schema key colliding with whatever arbitrary key a later annotation happens to pick.

```go
graphWriter.AddMetadata(g, "n1", "note", "looks wrong")
```

```
N n1 category=frontend
M n1 note=looks wrong
```

Metadata is node-scoped only (no `Graph`- or `Edge`-level metadata) — an edge has no single ID in this language once parallel edges exist (see one-to-many/many-to-many above), so "which edge does this belong to" has no clean answer without inventing edge IDs nothing else needs yet.

---

# Testing

```shell
go test ./...                  # unit tests
go test -cover ./...           # with coverage
```

The suite holds the language to two contracts rather than to coverage: `Write`
is byte-identical for the same `Graph` (attribute maps in sorted-key order,
directives in a fixed order), and `Write(g)` always round-trips back to an
equivalent `Graph` through `Parse`. A change that makes output prettier but
non-deterministic fails, because a caller diffing two rendered graphs depends
on the first, and an LLM handed a document and asked to edit it depends on the
second.

---

# 📦 Package layout

- [`model`](model) — the data model (`Graph`, `Group`, `Node`, `Edge`) and lexer token types.
- [`parser`](parser) — `Lexer` and `Parser`.
- [`graphWriter.go`](graphWriter.go) — the public API: `Parse`, `Write`, and the `NewGraph`/`AddNode`/`AddEdge`/`AddGroup`/`AddAttribute`/`AddMetadata`/`WithSubtitle` builder helpers.

---

# ⭐ Features

- **One line per fact.** A graph is a flat list of `T`/`S`/`A`/`G`/`N`/`M`/`E`
  directives — no nesting, no indentation, nothing to balance.
- **Schema-agnostic.** Nodes and edges carry a generic `Attributes` map, so a
  call graph and an architecture diagram round-trip through the same language.
- **Pairwise edges only.** Every edge line has the same fixed shape, which is
  both simpler to parse and far more reliable for an LLM to write or edit than
  a variable-arity one.
- **Metadata kept apart from attributes**, so a later annotation cannot collide
  with a key a caller's own schema owns.
- **Deterministic output.** The same `Graph` always writes byte-identically.
- **Lenient parsing.** A malformed line is collected into the returned error
  but does not stop the rest of the document — the `Graph` still carries
  everything that did parse.
- **Fluent builders** for going from plain Go data to a graph without
  hand-building the slices.
- **No dependencies** outside the standard library, plus testify for tests.
