// Package model holds the shapes graphWriter reads and writes: the graph (nodes, edges, groups and
// their attributes), the tokens of its lexer and the errors it returns.
package model

// Graph is one whole parsed/writable graph: a title/subtitle, optional
// graph-level Attributes, optional Groups (labeled boundaries a Node can
// sit inside), and the Nodes/Edges themselves. It's intentionally generic
// -- Attributes on Graph/Node/Edge are plain string maps rather than fixed
// fields, so one caller's shape (e.g. an architecture-flow diagram's
// "category"/"sublabel"/"path") and another's (e.g. a call-graph's
// "weight"/"approximate") can both round-trip through the same language
// without graphWriter needing to know either schema. Callers map their own
// named struct fields into/out of these Attributes at their own package
// boundary.
type Graph struct {
	Title      string
	Subtitle   string
	Attributes map[string]string
	Groups     []Group
	Nodes      []Node
	Edges      []Edge
}

// Group is a labeled boundary a Node can belong to (a deployment package, a
// process, a policy boundary, ...). Parent lets one Group nest inside
// another; "" means top-level.
type Group struct {
	ID     string
	Parent string
	Label  string

	// Description is what this group is for, possibly several lines. Carried
	// by the "D" directive (see Node.Description).
	Description string
}

// Node is one graph vertex. ID must be unique within a Graph and is what
// Edge.From/Edge.To reference. Attributes carries every other field a
// caller cares about (label, category, sublabel, path, group, weight,
// kind, external, ...) -- see the Graph doc comment for why this is a map
// rather than fixed fields.
//
// Metadata is a second, deliberately separate map for opaque, schema-less
// data -- a user's edit, an LLM's scratch note or confidence hint,
// anything that isn't one of a caller's own well-known Attributes keys.
// graphWriter never reads or validates it; it only carries it through
// Parse/Write untouched (see the "M" directive). Keeping it apart from
// Attributes avoids a real risk once two unrelated concerns write into the
// same map: a caller's schema key (say "category") colliding with
// whatever arbitrary key a later annotation happens to pick.
//
// Description is free prose about the node -- what it is for and what
// belongs in it, possibly several lines. It has its own field and its own
// directive ("D") because an Attributes value cannot hold it: attribute
// lists are split on ';' and end at a newline, and a description routinely
// contains both. On the wire a description is one line, a newline written
// as backslash-n and a backslash as two of them (see parser.EscapeText), so
// the document stays one directive per line.
type Node struct {
	ID          string
	Attributes  map[string]string
	Metadata    map[string]string
	Description string
}

// Edge is one directed, pairwise relationship between two Nodes (From ->
// To). Edges are deliberately never hyperedges (one edge spanning 3+
// nodes): a one-to-many or many-to-many relationship is expressed as
// several Edge values sharing an endpoint, not as one Edge with a list of
// endpoints. This keeps every edge the same fixed shape -- one atomic
// subject-relation-object fact per Edge -- which is both simpler to parse/
// write and far more reliable for an LLM to generate or edit than a
// variable-arity edge would be. Nothing enforces uniqueness of (From, To):
// parallel edges between the same pair (e.g. two different "type"
// attributes) are valid.
type Edge struct {
	From       string
	To         string
	Attributes map[string]string
}
