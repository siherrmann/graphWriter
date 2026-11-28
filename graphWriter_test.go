package graphWriter

import (
	"testing"

	"github.com/siherrmann/graphWriter/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		want      model.Graph
		wantErr   bool
		errSubstr string
	}{
		{
			name: "Valid full document",
			text: "T Title\nN n1 label=A\nE n1 n1 label=self\n",
			want: model.Graph{
				Title: "Title",
				Nodes: []model.Node{{ID: "n1", Attributes: map[string]string{"label": "A"}}},
				Edges: []model.Edge{{From: "n1", To: "n1", Attributes: map[string]string{"label": "self"}}},
			},
			wantErr: false,
		},
		{
			name:      "Malformed line returns error alongside partial graph",
			text:      "G onlyid\nN n1\n",
			want:      model.Graph{Nodes: []model.Node{{ID: "n1"}}},
			wantErr:   true,
			errSubstr: "malformed G directive",
		},
		{
			name: "Empty input",
			text: "",
			want: model.Graph{},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse(test.text)
			if test.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, model.ErrInvalid)
				assert.Contains(t, err.Error(), test.errSubstr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, test.want, got)
		})
	}

	t.Run("Description line for an unknown id reports an error but keeps valid ones", func(t *testing.T) {
		g, err := Parse("N a\nD b nope\nD a fine\n")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown node or group")
		require.Len(t, g.Nodes, 1)
		assert.Equal(t, "fine", g.Nodes[0].Description)
	})
}

func TestWrite(t *testing.T) {
	tests := []struct {
		name string
		g    model.Graph
		want string
	}{
		{
			name: "Zero value graph",
			g:    model.Graph{},
			want: "",
		},
		{
			name: "Title and subtitle only",
			g:    model.Graph{Title: "T", Subtitle: "S"},
			want: "T T\nS S\n",
		},
		{
			name: "Graph attributes written in sorted-key order",
			g:    model.Graph{Attributes: map[string]string{"z": "1", "a": "2"}},
			want: "A a=2\nA z=1\n",
		},
		{
			name: "Group with empty parent uses the \"-\" sentinel",
			g:    model.Graph{Groups: []model.Group{{ID: "g1", Parent: "", Label: "Label"}}},
			want: "G g1 - Label\n",
		},
		{
			name: "Group with parent",
			g:    model.Graph{Groups: []model.Group{{ID: "g1", Parent: "g0", Label: "Label"}}},
			want: "G g1 g0 Label\n",
		},
		{
			name: "Node without attributes has no trailing space",
			g:    model.Graph{Nodes: []model.Node{{ID: "n1"}}},
			want: "N n1\n",
		},
		{
			name: "Node with attributes in sorted-key order",
			g:    model.Graph{Nodes: []model.Node{{ID: "n1", Attributes: map[string]string{"z": "1", "a": "2"}}}},
			want: "N n1 a=2;z=1\n",
		},
		{
			name: "A node with no metadata gets no M line",
			g:    model.Graph{Nodes: []model.Node{{ID: "n1"}}},
			want: "N n1\n",
		},
		{
			name: "M lines come after every N line, sorted by node id regardless of N's own order",
			g: model.Graph{Nodes: []model.Node{
				{ID: "n2", Metadata: map[string]string{"note": "b"}},
				{ID: "n1", Metadata: map[string]string{"z": "1", "a": "2"}},
			}},
			want: "N n2\nN n1\nM n1 a=2;z=1\nM n2 note=b\n",
		},
		{
			name: "Edge without attributes has no trailing space",
			g:    model.Graph{Edges: []model.Edge{{From: "a", To: "b"}}},
			want: "E a b\n",
		},
		{
			name: "Edge with attributes in sorted-key order",
			g:    model.Graph{Edges: []model.Edge{{From: "a", To: "b", Attributes: map[string]string{"z": "1", "a": "2"}}}},
			want: "E a b a=2;z=1\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, Write(test.g))
		})
	}

	t.Run("Write then Parse round trips", func(t *testing.T) {
		tests := []struct {
			name string
			g    model.Graph
		}{
			{
				name: "Architecture-flow-shaped graph",
				g: model.Graph{
					Title:    "Flow",
					Subtitle: "What it does",
					Groups:   []model.Group{{ID: "g1", Label: "Frontend boundary"}},
					Nodes: []model.Node{
						{ID: "n1", Attributes: map[string]string{"category": "frontend", "sublabel": "detail", "path": "view/app.go"}},
					},
					Edges: []model.Edge{{From: "n1", To: "n1", Attributes: map[string]string{"label": "self-call"}}},
				},
			},
			{
				name: "Call-graph-shaped graph",
				g: model.Graph{
					Title: "Calls",
					Nodes: []model.Node{{ID: "pkgA", Attributes: map[string]string{"kind": "dir", "weight": "12"}}},
					Edges: []model.Edge{{From: "pkgA", To: "pkgB", Attributes: map[string]string{"weight": "3", "approximate": "true"}}},
				},
			},
			{
				name: "One-to-many is plain multiple edges",
				g: model.Graph{
					Edges: []model.Edge{
						{From: "a", To: "b"},
						{From: "a", To: "c"},
						{From: "a", To: "d"},
					},
				},
			},
			{
				name: "A node with metadata alongside attributes",
				g: model.Graph{
					Nodes: []model.Node{
						{ID: "n1", Attributes: map[string]string{"category": "frontend"}, Metadata: map[string]string{"note": "looks wrong"}},
						{ID: "n2"},
					},
				},
			},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				text := Write(test.g)
				got, err := Parse(text)
				require.NoError(t, err)
				assert.Equal(t, test.g, got)
			})
		}
	})

	t.Run("Output is deterministic across calls", func(t *testing.T) {
		g := *AddNode(NewGraph("T"), "n1", map[string]string{"z": "1", "a": "2", "m": "3"})
		first := Write(g)
		for i := 0; i < 5; i++ {
			assert.Equal(t, first, Write(g))
		}
	})

	t.Run("Descriptions are escaped and round trip", func(t *testing.T) {
		g := NewGraph("T")
		AddGroup(g, "g1", "", "Group")
		AddNode(g, "core/a.go", map[string]string{"kind": "file"})
		AddNode(g, "core/a.go:Run", nil)
		AddDescription(g, "g1", "a group; with a semicolon")
		AddDescription(g, "core/a.go", "Runs the loop.\nSecond line; with a semicolon and a back\\slash.")
		AddDescription(g, "missing", "ignored")

		text := Write(*g)
		assert.Contains(t, text, `D core/a.go Runs the loop.\nSecond line; with a semicolon and a back\\slash.`)
		assert.NotContains(t, text, "missing")

		parsed, err := Parse(text)
		require.NoError(t, err)
		require.Len(t, parsed.Groups, 1)
		require.Len(t, parsed.Nodes, 2)
		assert.Equal(t, "a group; with a semicolon", parsed.Groups[0].Description)
		assert.Equal(t, "Runs the loop.\nSecond line; with a semicolon and a back\\slash.", parsed.Nodes[0].Description)
		assert.Equal(t, "", parsed.Nodes[1].Description)
		assert.Equal(t, text, Write(parsed))
	})
}

func TestNewGraph(t *testing.T) {
	tests := []struct {
		name  string
		title string
	}{
		{name: "Non-empty title", title: "Architecture"},
		{name: "Empty title", title: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := NewGraph(test.title)
			require.NotNil(t, got)
			assert.Equal(t, test.title, got.Title)
			assert.Empty(t, got.Nodes)
			assert.Empty(t, got.Edges)
		})
	}
}

func TestWithSubtitle(t *testing.T) {
	tests := []struct {
		name     string
		subtitle string
	}{
		{name: "Non-empty subtitle", subtitle: "What it does"},
		{name: "Empty subtitle", subtitle: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewGraph("T")
			got := WithSubtitle(g, test.subtitle)
			assert.Same(t, g, got, "should return the same *model.Graph for chaining")
			assert.Equal(t, test.subtitle, g.Subtitle)
		})
	}
}

func TestAddAttribute(t *testing.T) {
	tests := []struct {
		name          string
		startingAttrs map[string]string
		key           string
		value         string
		want          map[string]string
	}{
		{
			name:          "Nil attribute map is initialized",
			startingAttrs: nil,
			key:           "generator",
			value:         "architecture",
			want:          map[string]string{"generator": "architecture"},
		},
		{
			name:          "Adds to an existing attribute map",
			startingAttrs: map[string]string{"a": "1"},
			key:           "b",
			value:         "2",
			want:          map[string]string{"a": "1", "b": "2"},
		},
		{
			name:          "Overwrites an existing key",
			startingAttrs: map[string]string{"a": "1"},
			key:           "a",
			value:         "2",
			want:          map[string]string{"a": "2"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := &model.Graph{Attributes: test.startingAttrs}
			got := AddAttribute(g, test.key, test.value)
			assert.Same(t, g, got)
			assert.Equal(t, test.want, g.Attributes)
		})
	}
}

func TestAddGroup(t *testing.T) {
	tests := []struct {
		name       string
		id, parent string
		label      string
	}{
		{name: "Top-level group", id: "g1", parent: "", label: "Frontend boundary"},
		{name: "Nested group", id: "g2", parent: "g1", label: "Inner"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewGraph("T")
			got := AddGroup(g, test.id, test.parent, test.label)
			assert.Same(t, g, got)
			require.Len(t, g.Groups, 1)
			assert.Equal(t, model.Group{ID: test.id, Parent: test.parent, Label: test.label}, g.Groups[0])
		})
	}
}

func TestAddNode(t *testing.T) {
	tests := []struct {
		name  string
		id    string
		attrs map[string]string
	}{
		{name: "Node with attributes", id: "n1", attrs: map[string]string{"label": "UI"}},
		{name: "Node with nil attributes", id: "n2", attrs: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewGraph("T")
			got := AddNode(g, test.id, test.attrs)
			assert.Same(t, g, got)
			require.Len(t, g.Nodes, 1)
			assert.Equal(t, model.Node{ID: test.id, Attributes: test.attrs}, g.Nodes[0])
		})
	}
}

func TestAddEdge(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
		attrs    map[string]string
	}{
		{name: "Edge with attributes", from: "a", to: "b", attrs: map[string]string{"label": "calls"}},
		{name: "Edge with nil attributes", from: "a", to: "c", attrs: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewGraph("T")
			got := AddEdge(g, test.from, test.to, test.attrs)
			assert.Same(t, g, got)
			require.Len(t, g.Edges, 1)
			assert.Equal(t, model.Edge{From: test.from, To: test.to, Attributes: test.attrs}, g.Edges[0])
		})
	}
}

func TestAddMetadata(t *testing.T) {
	tests := []struct {
		name       string
		nodes      []model.Node
		nodeID     string
		key, value string
		want       []model.Node
	}{
		{
			name:   "Sets metadata on an existing node with none yet",
			nodes:  []model.Node{{ID: "n1"}},
			nodeID: "n1", key: "note", value: "looks wrong",
			want: []model.Node{{ID: "n1", Metadata: map[string]string{"note": "looks wrong"}}},
		},
		{
			name:   "Adds to an existing metadata map",
			nodes:  []model.Node{{ID: "n1", Metadata: map[string]string{"a": "1"}}},
			nodeID: "n1", key: "b", value: "2",
			want: []model.Node{{ID: "n1", Metadata: map[string]string{"a": "1", "b": "2"}}},
		},
		{
			name:   "Unknown node id is a silent no-op",
			nodes:  []model.Node{{ID: "n1"}},
			nodeID: "ghost", key: "note", value: "x",
			want: []model.Node{{ID: "n1"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := &model.Graph{Nodes: test.nodes}
			got := AddMetadata(g, test.nodeID, test.key, test.value)
			assert.Same(t, g, got)
			assert.Equal(t, test.want, g.Nodes)
		})
	}
}

func TestDashIfEmpty(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "Empty string becomes dash", in: "", want: "-"},
		{name: "Non-empty string is unchanged", in: "value", want: "value"},
		{name: "A literal dash is unchanged", in: "-", want: "-"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, dashIfEmpty(test.in))
		})
	}
}

func TestSortedNodesByID(t *testing.T) {
	tests := []struct {
		name  string
		nodes []model.Node
		want  []model.Node
	}{
		{name: "Nil slice", nodes: nil, want: []model.Node{}},
		{
			name:  "Sorts by ID",
			nodes: []model.Node{{ID: "b"}, {ID: "a"}},
			want:  []model.Node{{ID: "a"}, {ID: "b"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, sortedNodesByID(test.nodes))
			if len(test.nodes) == 2 {
				assert.Equal(t, "b", test.nodes[0].ID, "must not reorder the input slice itself")
			}
		})
	}
}

func TestSortedKeys(t *testing.T) {
	tests := []struct {
		name string
		m    map[string]string
		want []string
	}{
		{name: "Nil map", m: nil, want: []string{}},
		{name: "Empty map", m: map[string]string{}, want: []string{}},
		{name: "Unsorted keys are sorted", m: map[string]string{"z": "1", "a": "2", "m": "3"}, want: []string{"a", "m", "z"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, sortedKeys(test.m))
		})
	}
}

func TestWriteAttributeList(t *testing.T) {
	tests := []struct {
		name  string
		attrs map[string]string
		want  string
	}{
		{name: "Nil attributes", attrs: nil, want: ""},
		{name: "Empty attributes", attrs: map[string]string{}, want: ""},
		{name: "Single attribute", attrs: map[string]string{"a": "1"}, want: "a=1"},
		{name: "Multiple attributes in sorted-key order", attrs: map[string]string{"z": "1", "a": "2"}, want: "a=2;z=1"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, writeAttributeList(test.attrs))
		})
	}
}

func TestOptionalAttributeSuffix(t *testing.T) {
	tests := []struct {
		name  string
		attrs map[string]string
		want  string
	}{
		{name: "No attributes yields no suffix", attrs: nil, want: ""},
		{name: "Attributes are prefixed with a single space", attrs: map[string]string{"a": "1"}, want: " a=1"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, optionalAttributeSuffix(test.attrs))
		})
	}
}

func TestAddDescription(t *testing.T) {
	tests := []struct {
		name       string
		g          model.Graph
		id, desc   string
		wantNodes  []model.Node
		wantGroups []model.Group
	}{
		{
			name:      "Sets description on a node",
			g:         model.Graph{Nodes: []model.Node{{ID: "n1"}}},
			id:        "n1",
			desc:      "hello",
			wantNodes: []model.Node{{ID: "n1", Description: "hello"}},
		},
		{
			name:       "Sets description on a group",
			g:          model.Graph{Groups: []model.Group{{ID: "g1"}}},
			id:         "g1",
			desc:       "grp",
			wantGroups: []model.Group{{ID: "g1", Description: "grp"}},
		},
		{
			name: "Node wins over a group with the same id",
			g: model.Graph{
				Nodes:  []model.Node{{ID: "x"}},
				Groups: []model.Group{{ID: "x"}},
			},
			id:         "x",
			desc:       "d",
			wantNodes:  []model.Node{{ID: "x", Description: "d"}},
			wantGroups: []model.Group{{ID: "x"}},
		},
		{
			name:      "Unknown id is a silent no-op",
			g:         model.Graph{Nodes: []model.Node{{ID: "n1"}}},
			id:        "ghost",
			desc:      "x",
			wantNodes: []model.Node{{ID: "n1"}},
		},
		{
			name:      "Overwrites an existing description",
			g:         model.Graph{Nodes: []model.Node{{ID: "n1", Description: "old"}}},
			id:        "n1",
			desc:      "new",
			wantNodes: []model.Node{{ID: "n1", Description: "new"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := test.g
			got := AddDescription(&g, test.id, test.desc)
			assert.Same(t, &g, got)
			assert.Equal(t, test.wantNodes, g.Nodes)
			assert.Equal(t, test.wantGroups, g.Groups)
		})
	}
}

// FuzzParse checks that no document makes Parse panic and that whatever it parses writes and
// parses back to the same graph.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		"T Title\nS Sub\nA k=v\nG g - Group\nN a kind=svc;x=1\nN b\nE a b w=2\nD a two\\nlines\nM a m=1\n",
		"N a\nD b nope\n",
		"E a\nG x\nA novalue\n",
		"Q unknown line\n\n\r\n",
		"N a k=v=w; ;=x\n",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		g, err := Parse(text)
		if err != nil {
			return
		}
		again, err := Parse(Write(g))
		require.NoError(t, err)
		assert.Equal(t, normalize(g), normalize(again))
	})
}

// normalize drops the differences Write is allowed to make: an empty map and a nil map are the
// same graph.
func normalize(g model.Graph) model.Graph {
	empty := func(m map[string]string) map[string]string {
		if len(m) == 0 {
			return nil
		}
		return m
	}
	g.Attributes = empty(g.Attributes)
	for i := range g.Nodes {
		g.Nodes[i].Attributes = empty(g.Nodes[i].Attributes)
		g.Nodes[i].Metadata = empty(g.Nodes[i].Metadata)
	}
	for i := range g.Edges {
		g.Edges[i].Attributes = empty(g.Edges[i].Attributes)
	}
	return g
}
