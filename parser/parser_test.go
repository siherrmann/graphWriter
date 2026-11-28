package parser

import (
	"strings"
	"testing"

	"github.com/siherrmann/graphWriter/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewParser(t *testing.T) {
	t.Run("starts without input, errors or tokens", func(t *testing.T) {
		p := NewParser()
		require.NotNil(t, p)
		assert.Nil(t, p.lexer)
		assert.Nil(t, p.errors)
		assert.Equal(t, model.Token{}, p.currentToken)
		assert.Equal(t, model.Token{}, p.peekToken)
	})
}

func TestParser_Parse(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      model.Graph
		wantErr   bool
		errSubstr string
	}{
		{
			name:  "Full document with title, subtitle, attribute, group, nodes, metadata and an edge",
			input: "T Architecture\nS What it does\nA generator=architecture\nG g1 - Frontend boundary\nN n1 label=UI;category=frontend;group=g1\nN n2 label=API\nM n1 note=looks wrong\nE n1 n2 label=calls\n",
			want: model.Graph{
				Title:      "Architecture",
				Subtitle:   "What it does",
				Attributes: map[string]string{"generator": "architecture"},
				Groups:     []model.Group{{ID: "g1", Parent: "", Label: "Frontend boundary"}},
				Nodes: []model.Node{
					{ID: "n1", Attributes: map[string]string{"label": "UI", "category": "frontend", "group": "g1"}, Metadata: map[string]string{"note": "looks wrong"}},
					{ID: "n2", Attributes: map[string]string{"label": "API"}},
				},
				Edges: []model.Edge{{From: "n1", To: "n2", Attributes: map[string]string{"label": "calls"}}},
			},
		},
		{
			name:      "M for an unknown node id reports an error",
			input:     "N n1\nM ghost note=x\n",
			want:      model.Graph{Nodes: []model.Node{{ID: "n1"}}},
			wantErr:   true,
			errSubstr: `unknown node "ghost"`,
		},
		{
			name:  "One-to-many relationship is several edges sharing an endpoint",
			input: "E a b\nE a c\nE a d\n",
			want: model.Graph{Edges: []model.Edge{
				{From: "a", To: "b"},
				{From: "a", To: "c"},
				{From: "a", To: "d"},
			}},
		},
		{
			name:  "Blank lines and unrecognized tags are skipped silently",
			input: "T Title\n\nX something unrecognized\nN n1\n",
			want:  model.Graph{Title: "Title", Nodes: []model.Node{{ID: "n1"}}},
		},
		{
			name:      "A malformed line reports an error but parsing continues",
			input:     "G onlyid\nN n1\n",
			want:      model.Graph{Nodes: []model.Node{{ID: "n1"}}},
			wantErr:   true,
			errSubstr: "malformed G directive",
		},
		{
			name:      "A malformed attribute reports an error but keeps the valid ones",
			input:     "N n1 label=UI;bogus\n",
			want:      model.Graph{Nodes: []model.Node{{ID: "n1", Attributes: map[string]string{"label": "UI"}}}},
			wantErr:   true,
			errSubstr: `attribute "bogus" has no value`,
		},
		{
			name:      "A node may not reuse the id of a group",
			input:     "G x - Box\nN x\n",
			want:      model.Graph{Groups: []model.Group{{ID: "x", Label: "Box"}}},
			wantErr:   true,
			errSubstr: "already declared",
		},
		{
			name:      "A graph attribute without a key reports an error",
			input:     "A =v\n",
			want:      model.Graph{},
			wantErr:   true,
			errSubstr: "malformed graph attribute",
		},
		{
			name:  "A description drops carriage returns, as EscapeText does",
			input: "N a\nD a x\ry\\nz\n",
			want:  model.Graph{Nodes: []model.Node{{ID: "a", Description: "xy\nz"}}},
		},
		{
			name:  "Empty input yields a zero-value graph",
			input: "",
			want:  model.Graph{},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewParser().Parse(test.input)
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
}

func TestParser_nextToken(t *testing.T) {
	t.Run("Priming advances current/peek through the token stream", func(t *testing.T) {
		p := &Parser{lexer: NewLexer("T Title\n")}
		assert.Equal(t, model.Token{}, p.currentToken)

		p.nextToken()
		assert.Equal(t, model.Token{}, p.currentToken, "first call should shift in the initial zero-value peek")
		assert.Equal(t, model.LEXER_TAG, p.peekToken.Type)

		p.nextToken()
		assert.Equal(t, model.LEXER_TAG, p.currentToken.Type)
		assert.Equal(t, model.LEXER_REST, p.peekToken.Type)
	})

	t.Run("Continues to yield EOF once input is exhausted", func(t *testing.T) {
		p := &Parser{lexer: NewLexer("")}
		p.nextToken()
		p.nextToken()
		assert.Equal(t, model.LEXER_EOF, p.currentToken.Type)
		p.nextToken()
		assert.Equal(t, model.LEXER_EOF, p.currentToken.Type)
	})
}

func TestParser_currentTokenTypeIs(t *testing.T) {
	tests := []struct {
		name    string
		current model.TokenType
		check   model.TokenType
		want    bool
	}{
		{name: "Matching type returns true", current: model.LEXER_TAG, check: model.LEXER_TAG, want: true},
		{name: "Different type returns false", current: model.LEXER_TAG, check: model.LEXER_WORD, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := &Parser{currentToken: model.Token{Type: test.current}}
			assert.Equal(t, test.want, p.currentTokenTypeIs(test.check))
		})
	}
}

// primedParser returns a parser over line with its current and peek token read, as Parse leaves it.
func primedParser(t *testing.T, line string) *Parser {
	t.Helper()
	p := &Parser{lexer: NewLexer(line)}
	p.nextToken()
	p.nextToken()
	require.True(t, p.currentTokenTypeIs(model.LEXER_TAG), "test input must start with a directive tag")
	return p
}

func TestParser_parseLine(t *testing.T) {
	t.Run("T sets the title", func(t *testing.T) {
		p := primedParser(t, "T My Title\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Empty(t, p.Errors())
		assert.Equal(t, "My Title", g.Title)
	})

	t.Run("S sets the subtitle", func(t *testing.T) {
		p := primedParser(t, "S My Subtitle\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Empty(t, p.Errors())
		assert.Equal(t, "My Subtitle", g.Subtitle)
	})

	t.Run("A sets a graph attribute", func(t *testing.T) {
		p := primedParser(t, "A generator=architecture\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Empty(t, p.Errors())
		assert.Equal(t, map[string]string{"generator": "architecture"}, g.Attributes)
	})

	t.Run("A without '=' reports an error", func(t *testing.T) {
		p := primedParser(t, "A malformed\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Contains(t, p.Errors(), "malformed graph attribute")
		assert.Nil(t, g.Attributes)
	})

	t.Run("G appends a group", func(t *testing.T) {
		p := primedParser(t, "G g1 - Frontend boundary\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Empty(t, p.Errors())
		require.Len(t, g.Groups, 1)
		assert.Equal(t, model.Group{ID: "g1", Parent: "", Label: "Frontend boundary"}, g.Groups[0])
	})

	t.Run("G missing its parent field reports an error", func(t *testing.T) {
		p := primedParser(t, "G onlyid\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Contains(t, p.Errors(), "malformed G directive")
		assert.Empty(t, g.Groups)
	})

	t.Run("N appends a node", func(t *testing.T) {
		p := primedParser(t, "N n1 label=UI\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Empty(t, p.Errors())
		require.Len(t, g.Nodes, 1)
		assert.Equal(t, model.Node{ID: "n1", Attributes: map[string]string{"label": "UI"}}, g.Nodes[0])
	})

	t.Run("N missing its id reports an error", func(t *testing.T) {
		p := primedParser(t, "N\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Contains(t, p.Errors(), "malformed N directive")
		assert.Empty(t, g.Nodes)
	})

	t.Run("E appends an edge", func(t *testing.T) {
		p := primedParser(t, "E n1 n2 label=calls\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Empty(t, p.Errors())
		require.Len(t, g.Edges, 1)
		assert.Equal(t, model.Edge{From: "n1", To: "n2", Attributes: map[string]string{"label": "calls"}}, g.Edges[0])
	})

	t.Run("E with a malformed attribute reports an error but keeps the edge", func(t *testing.T) {
		p := primedParser(t, "E n1 n2 bogus\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Contains(t, p.Errors(), `attribute "bogus" has no value`)
		require.Len(t, g.Edges, 1)
		assert.Equal(t, model.Edge{From: "n1", To: "n2", Attributes: map[string]string{}}, g.Edges[0])
	})

	t.Run("E missing its to field reports an error", func(t *testing.T) {
		p := primedParser(t, "E n1\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Contains(t, p.Errors(), "malformed E directive")
		assert.Empty(t, g.Edges)
	})

	t.Run("M appends metadata to an existing node", func(t *testing.T) {
		p := primedParser(t, "M n1 note=looks wrong\n")
		g := model.Graph{Nodes: []model.Node{{ID: "n1"}}}
		p.parseLine(&g)
		assert.Empty(t, p.Errors())
		assert.Equal(t, map[string]string{"note": "looks wrong"}, g.Nodes[0].Metadata)
	})

	t.Run("M for an unknown node id reports an error", func(t *testing.T) {
		p := primedParser(t, "M ghost note=x\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Contains(t, p.Errors(), `unknown node "ghost"`)
	})

	t.Run("M missing its node id reports an error", func(t *testing.T) {
		p := primedParser(t, "M\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Contains(t, p.Errors(), "malformed M directive")
	})

	t.Run("Unknown tag is skipped without an error", func(t *testing.T) {
		p := primedParser(t, "X whatever\n")
		var g model.Graph
		p.parseLine(&g)
		assert.Empty(t, p.Errors())
		assert.Equal(t, model.Graph{}, g)
	})
}

func TestParser_consumeWord(t *testing.T) {
	tests := []struct {
		name      string
		current   model.Token
		wantOk    bool
		wantValue string
	}{
		{name: "Current token is a WORD", current: model.Token{Type: model.LEXER_WORD, Literal: "abc"}, wantOk: true, wantValue: "abc"},
		{name: "Current token is not a WORD", current: model.Token{Type: model.LEXER_REST, Literal: "xyz"}, wantOk: false, wantValue: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := &Parser{lexer: NewLexer(""), currentToken: test.current}
			got, ok := p.consumeWord()
			assert.Equal(t, test.wantOk, ok)
			assert.Equal(t, test.wantValue, got)
			if test.wantOk {
				assert.NotEqual(t, test.current, p.currentToken, "a matched WORD should be consumed")
			} else {
				assert.Equal(t, test.current, p.currentToken, "a non-WORD token should be left in place")
			}
		})
	}
}

func TestParser_consumeRest(t *testing.T) {
	tests := []struct {
		name      string
		current   model.Token
		wantValue string
	}{
		{name: "Current token is REST", current: model.Token{Type: model.LEXER_REST, Literal: "some text"}, wantValue: "some text"},
		{name: "Current token is NEWLINE (an absent rest field is empty, not an error)", current: model.Token{Type: model.LEXER_NEWLINE}, wantValue: ""},
		{name: "Current token is EOF", current: model.Token{Type: model.LEXER_EOF}, wantValue: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := &Parser{lexer: NewLexer(""), currentToken: test.current}
			got := p.consumeRest()
			assert.Equal(t, test.wantValue, got)
			if test.current.Type == model.LEXER_REST {
				assert.NotEqual(t, test.current, p.currentToken, "a matched REST should be consumed")
			} else {
				assert.Equal(t, test.current, p.currentToken, "a non-REST token should be left in place")
			}
		})
	}
}

func TestParser_finishLine(t *testing.T) {
	t.Run("Already at NEWLINE just consumes it", func(t *testing.T) {
		p := &Parser{lexer: NewLexer("N x\nE a b\n")}
		for !p.currentTokenTypeIs(model.LEXER_NEWLINE) {
			p.nextToken()
		}

		p.finishLine()
		assert.Equal(t, model.LEXER_TAG, p.currentToken.Type)
		assert.Equal(t, "E", p.currentToken.Literal)
	})

	t.Run("Already at EOF leaves it in place", func(t *testing.T) {
		p := &Parser{lexer: NewLexer("")}
		p.nextToken()
		p.nextToken()
		require.True(t, p.currentTokenTypeIs(model.LEXER_EOF))

		p.finishLine()
		assert.True(t, p.currentTokenTypeIs(model.LEXER_EOF))
	})

	t.Run("Drains any tokens left over before the newline", func(t *testing.T) {
		p := &Parser{
			lexer:        NewLexer(""),
			currentToken: model.Token{Type: model.LEXER_WORD, Literal: "leftover"},
			peekToken:    model.Token{Type: model.LEXER_NEWLINE},
		}
		p.finishLine()
		assert.True(t, p.currentTokenTypeIs(model.LEXER_EOF))
	})
}

func TestParser_parseError(t *testing.T) {
	t.Run("Appends a single error", func(t *testing.T) {
		p := &Parser{}
		p.parseError("first")
		assert.Equal(t, []string{"first"}, p.errors)
	})

	t.Run("Appends multiple errors in order", func(t *testing.T) {
		p := &Parser{}
		p.parseError("first")
		p.parseError("second")
		assert.Equal(t, []string{"first", "second"}, p.errors)
	})
}

func TestParser_Errors(t *testing.T) {
	tests := []struct {
		name   string
		errors []string
		want   string
	}{
		{name: "No errors", errors: nil, want: ""},
		{name: "One error", errors: []string{"first"}, want: "first"},
		{name: "Multiple errors are joined", errors: []string{"first", "second"}, want: "first; second"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := &Parser{errors: test.errors}
			assert.Equal(t, test.want, p.Errors())
		})
	}
}

func TestParseAttributeList(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      map[string]string
		wantErr   bool
		errSubstr string
	}{
		{name: "Empty string yields no attributes and no error", input: "", want: nil},
		{name: "Single valid pair", input: "label=UI", want: map[string]string{"label": "UI"}},
		{name: "Multiple valid pairs", input: "a=1;b=2", want: map[string]string{"a": "1", "b": "2"}},
		{
			name:      "A pair with no '=' reports an error and is excluded",
			input:     "bogus",
			want:      map[string]string{},
			wantErr:   true,
			errSubstr: `attribute "bogus" has no value`,
		},
		{
			name:      "A malformed pair reports an error but keeps the valid ones",
			input:     "label=UI;bogus",
			want:      map[string]string{"label": "UI"},
			wantErr:   true,
			errSubstr: `attribute "bogus" has no value`,
		},
		{
			name:      "An empty key reports an error but the pair is still kept",
			input:     "=value",
			want:      map[string]string{"": "value"},
			wantErr:   true,
			errSubstr: "empty attribute key",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseAttributeList(test.input, 1)
			if test.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), test.errSubstr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, test.want, got)
		})
	}
}

func TestDashToEmpty(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "A dash becomes empty", in: "-", want: ""},
		{name: "Any other value is unchanged", in: "value", want: "value"},
		{name: "An already-empty string stays empty", in: "", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, dashToEmpty(test.in))
		})
	}
}

func TestFindNode(t *testing.T) {
	g := &model.Graph{Nodes: []model.Node{{ID: "a"}, {ID: "b"}}}
	t.Run("Finds an existing node and returns a pointer into the graph", func(t *testing.T) {
		n := findNode(g, "b")
		require.NotNil(t, n)
		assert.Equal(t, "b", n.ID)
		assert.Same(t, &g.Nodes[1], n)
	})
	t.Run("Unknown id returns nil", func(t *testing.T) {
		assert.Nil(t, findNode(g, "zzz"))
	})
	t.Run("Empty graph returns nil", func(t *testing.T) {
		assert.Nil(t, findNode(&model.Graph{}, "a"))
	})
}

func TestFindGroup(t *testing.T) {
	g := &model.Graph{Groups: []model.Group{{ID: "g1"}, {ID: "g2"}}}
	t.Run("Finds an existing group and returns a pointer into the graph", func(t *testing.T) {
		grp := findGroup(g, "g2")
		require.NotNil(t, grp)
		assert.Equal(t, "g2", grp.ID)
		assert.Same(t, &g.Groups[1], grp)
	})
	t.Run("Unknown id returns nil", func(t *testing.T) {
		assert.Nil(t, findGroup(g, "zzz"))
	})
	t.Run("Empty graph returns nil", func(t *testing.T) {
		assert.Nil(t, findGroup(&model.Graph{}, "g1"))
	})
}

func TestEscapeText(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"Plain text is unchanged", "hello", "hello"},
		{"Empty string", "", ""},
		{"Newline becomes backslash n", "a\nb", `a\nb`},
		{"Backslash is doubled", "a" + bs + "b", "a" + bs + bs + "b"},
		{"Carriage returns are dropped", "a\r\nb", `a\nb`},
		{"Literal backslash n is not confused with a newline", "a" + bs + "n", "a" + bs + bs + "n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, EscapeText(test.in))
		})
	}
}

func TestUnescapeText(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"Plain text is unchanged", "hello", "hello"},
		{"Empty string", "", ""},
		{"Backslash n becomes newline", `a\nb`, "a\nb"},
		{"Double backslash becomes one", "a" + bs + bs + "b", "a" + bs + "b"},
		{"Trailing lone backslash is kept", `a\`, `a\`},
		{"Unknown escape is kept verbatim", `a\tb`, `a\tb`},
		{"Escaped backslash followed by n stays literal", bs + bs + "n", bs + "n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, UnescapeText(test.in))
		})
	}
	t.Run("Roundtrips with EscapeText", func(t *testing.T) {
		for _, s := range []string{"", "a\nb", `x\y`, `\n`, "multi\nline\text\n"} {
			assert.Equal(t, s, UnescapeText(EscapeText(s)))
		}
	})
}

// bs is a single backslash, spelled without escapes for readability.
const bs = string(rune(92))

func TestParser_declared(t *testing.T) {
	g := &model.Graph{Nodes: []model.Node{{ID: "n"}}, Groups: []model.Group{{ID: "g"}}}
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "a new id is not declared", id: "x", want: false},
		{name: "a node id is declared", id: "n", want: true},
		{name: "a group id is declared", id: "g", want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := NewParser()
			assert.Equal(t, test.want, p.declared(g, test.id, 3))
			if test.want {
				assert.Equal(t, `line 3: id "`+test.id+`" is already declared`, p.Errors())
			} else {
				assert.Empty(t, p.Errors())
			}
		})
	}
}

// FuzzUnescapeText checks that escaped text always unescapes to itself (without carriage returns).
func FuzzUnescapeText(f *testing.F) {
	for _, seed := range []string{"plain", "two\nlines", `back\slash`, `\n literal`, "a\r\nb", `\`} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		assert.Equal(t, strings.ReplaceAll(s, "\r", ""), UnescapeText(EscapeText(s)))
	})
}
