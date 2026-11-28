// Package model holds the shapes graphWriter reads and writes: the graph (nodes, edges, groups and
// their attributes), the tokens of its lexer and the errors it returns.
package model

// Graph is one graph document. Attributes on the graph, its nodes and edges are plain string maps
// instead of fixed fields, so callers with different schemas use the same language and map their
// own fields in and out at their boundary.
//
// Parameters:
//   - Title, Subtitle: the T and S lines.
//   - Attributes: graph-level key=value pairs (A lines).
//   - Groups, Nodes, Edges: in the order of their G, N and E lines.
type Graph struct {
	Title      string
	Subtitle   string
	Attributes map[string]string
	Groups     []Group
	Nodes      []Node
	Edges      []Edge
}

// Group is a labeled boundary nodes can belong to (a package, a process, ...).
//
// Parameters:
//   - ID: unique among the groups and nodes of a graph.
//   - Parent: the ID of the enclosing group, "" for a top-level group.
//   - Label: the text shown for the group.
//   - Description: free prose, possibly several lines (D line).
type Group struct {
	ID          string
	Parent      string
	Label       string
	Description string
}

// Node is one vertex of a graph.
//
// Parameters:
//   - ID: unique among the groups and nodes of a graph; edges refer to it.
//   - Attributes: the caller's own fields (label, category, path, ...).
//   - Metadata: opaque data graphWriter only carries through (M line), kept apart from Attributes
//     so annotations cannot collide with the caller's schema keys.
//   - Description: free prose, possibly several lines (D line). It has its own field because
//     attribute lists end at a ';' or a newline.
type Node struct {
	ID          string
	Attributes  map[string]string
	Metadata    map[string]string
	Description string
}

// Edge is one directed relationship from one node to another. Edges are always pairwise: a
// one-to-many relationship is several edges sharing an endpoint, which keeps every line the same
// shape and easy for an LLM to write. Parallel edges between the same pair are allowed.
type Edge struct {
	From       string
	To         string
	Attributes map[string]string
}
