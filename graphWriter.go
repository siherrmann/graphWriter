// Package graphWriter is a small, LLM-friendly text language for a graph
// of nodes, edges, and optional groups -- plus the parser and writer that
// convert between it and model.Graph. It exists so a caller can build a
// graph from plain Go data (nodes, edges, ...), get back one compact
// string for it, hand that string to a frontend or an LLM, and parse
// whatever comes back into the same structured shape -- see the model
// package's doc comments for why nodes/edges carry a generic Attributes
// map rather than any fixed schema, and why edges are always pairwise
// (never hyperedges).
package graphWriter

import (
	"fmt"
	"sort"
	"strings"

	"github.com/siherrmann/graphWriter/model"
	"github.com/siherrmann/graphWriter/parser"
)

// Parse reads a graphWriter document into a model.Graph. Unknown directive lines are skipped;
// malformed ones are collected and returned together as one error wrapping model.ErrInvalid,
// with the graph parsed from the well-formed lines.
func Parse(text string) (model.Graph, error) {
	return parser.NewParser().Parse(text)
}

// Write renders g as a graphWriter document. The output is deterministic: graph attributes and
// every attribute list are sorted by key, and metadata lines by node id, so the same graph always
// gives the same text.
func Write(g model.Graph) string {
	var sb strings.Builder

	if g.Title != "" {
		fmt.Fprintf(&sb, "T %s\n", g.Title)
	}
	if g.Subtitle != "" {
		fmt.Fprintf(&sb, "S %s\n", g.Subtitle)
	}
	for _, key := range sortedKeys(g.Attributes) {
		fmt.Fprintf(&sb, "A %s=%s\n", key, g.Attributes[key])
	}
	for _, group := range g.Groups {
		fmt.Fprintf(&sb, "G %s %s %s\n", group.ID, dashIfEmpty(group.Parent), group.Label)
	}
	for _, node := range g.Nodes {
		sb.WriteString("N " + node.ID + optionalAttributeSuffix(node.Attributes) + "\n")
	}

	for _, group := range g.Groups {
		if group.Description != "" {
			sb.WriteString("D " + group.ID + " " + parser.EscapeText(group.Description) + "\n")
		}
	}
	for _, node := range g.Nodes {
		if node.Description != "" {
			sb.WriteString("D " + node.ID + " " + parser.EscapeText(node.Description) + "\n")
		}
	}
	for _, node := range sortedNodesByID(g.Nodes) {
		if len(node.Metadata) > 0 {
			sb.WriteString("M " + node.ID + optionalAttributeSuffix(node.Metadata) + "\n")
		}
	}
	for _, edge := range g.Edges {
		sb.WriteString(fmt.Sprintf("E %s %s", edge.From, edge.To) + optionalAttributeSuffix(edge.Attributes) + "\n")
	}

	return sb.String()
}

// NewGraph returns an empty graph with the given title.
func NewGraph(title string) *model.Graph {
	return &model.Graph{Title: title}
}

// WithSubtitle sets the subtitle of g and returns g, so the builders chain.
func WithSubtitle(g *model.Graph, subtitle string) *model.Graph {
	g.Subtitle = subtitle
	return g
}

// AddAttribute sets a graph-level attribute of g and returns g.
func AddAttribute(g *model.Graph, key, value string) *model.Graph {
	if g.Attributes == nil {
		g.Attributes = map[string]string{}
	}
	g.Attributes[key] = value
	return g
}

// AddGroup appends a group to g and returns g; parent "" makes it a top-level group.
func AddGroup(g *model.Graph, id, parent, label string) *model.Graph {
	g.Groups = append(g.Groups, model.Group{ID: id, Parent: parent, Label: label})
	return g
}

// AddNode appends a node with the given attributes to g and returns g.
func AddNode(g *model.Graph, id string, attrs map[string]string) *model.Graph {
	g.Nodes = append(g.Nodes, model.Node{ID: id, Attributes: attrs})
	return g
}

// AddEdge appends an edge from one node id to another to g and returns g.
func AddEdge(g *model.Graph, from, to string, attrs map[string]string) *model.Graph {
	g.Edges = append(g.Edges, model.Edge{From: from, To: to, Attributes: attrs})
	return g
}

// AddDescription sets the description of the node with the given id, or of the group when no
// node has it, and returns g. An unknown id changes nothing.
func AddDescription(g *model.Graph, id, description string) *model.Graph {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			g.Nodes[i].Description = description
			return g
		}
	}
	for i := range g.Groups {
		if g.Groups[i].ID == id {
			g.Groups[i].Description = description
			break
		}
	}
	return g
}

// AddMetadata sets one metadata entry of the node with the given id and returns g. An unknown id
// changes nothing.
func AddMetadata(g *model.Graph, nodeID, key, value string) *model.Graph {
	for i := range g.Nodes {
		if g.Nodes[i].ID == nodeID {
			if g.Nodes[i].Metadata == nil {
				g.Nodes[i].Metadata = map[string]string{}
			}
			g.Nodes[i].Metadata[key] = value
			break
		}
	}
	return g
}

// dashIfEmpty writes an empty group parent as "-", because the G line needs a word in that place.
func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// sortedNodesByID returns a copy of nodes sorted by id, leaving the order of g.Nodes untouched.
func sortedNodesByID(nodes []model.Node) []model.Node {
	sorted := make([]model.Node, len(nodes))
	copy(sorted, nodes)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	return sorted
}

// sortedKeys returns the keys of m in order, so Write does not depend on map iteration order.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// writeAttributeList renders attrs as "key=value;key=value", sorted by key.
func writeAttributeList(attrs map[string]string) string {
	keys := sortedKeys(attrs)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+attrs[k])
	}
	return strings.Join(pairs, ";")
}

// optionalAttributeSuffix is the attribute list of a line with its leading space, or "" when
// there are no attributes.
func optionalAttributeSuffix(attrs map[string]string) string {
	if list := writeAttributeList(attrs); list != "" {
		return " " + list
	}
	return ""
}
