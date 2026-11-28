package parser

import (
	"testing"

	"github.com/siherrmann/graphWriter/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tokenPair is a token without its position, so the expectations stay readable.
type tokenPair struct {
	Type    model.TokenType
	Literal string
}

func toPairs(tokens []model.Token) []tokenPair {
	if len(tokens) == 0 {
		return nil
	}
	pairs := make([]tokenPair, len(tokens))
	for i, tok := range tokens {
		pairs[i] = tokenPair{Type: tok.Type, Literal: tok.Literal}
	}
	return pairs
}

func collectTokens(input string) []model.Token {
	l := NewLexer(input)
	var tokens []model.Token
	for {
		t := l.NextToken()
		tokens = append(tokens, t)
		if t.Type == model.LEXER_EOF {
			return tokens
		}
	}
}

func TestNewLexer(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantChar  rune
		wantLine  int
		wantStart bool
	}{
		{name: "Non-empty input starts at its first rune", input: "abc", wantChar: 'a', wantLine: 1, wantStart: true},
		{name: "Empty input starts at EOF sentinel", input: "", wantChar: 0, wantLine: 1, wantStart: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := NewLexer(test.input)
			require.NotNil(t, l)
			assert.Equal(t, test.wantChar, l.char)
			assert.Equal(t, test.wantLine, l.line)
			assert.Equal(t, test.wantStart, l.atLineStart)
			assert.Equal(t, 0, l.position)
		})
	}
}

func TestLexer_readChar(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []rune
	}{
		{name: "Advances through each rune then rests at EOF", input: "ab", want: []rune{'b', 0, 0}},
		{name: "Empty input is already at EOF", input: "", want: []rune{0, 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := NewLexer(test.input)
			for i, want := range test.want {
				l.readChar()
				assert.Equal(t, want, l.char, "char after readChar() call #%d", i+1)
			}
		})
	}
}

func TestLexer_readWord(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantLiteral string
		wantNext    rune
	}{
		{name: "Stops at a space", input: "hello world", wantLiteral: "hello", wantNext: ' '},
		{name: "Stops at a newline", input: "word\nrest", wantLiteral: "word", wantNext: '\n'},
		{name: "Stops at EOF", input: "word", wantLiteral: "word", wantNext: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := NewLexer(test.input)
			tok := l.readWord()
			assert.Equal(t, model.LEXER_WORD, tok.Type)
			assert.Equal(t, test.wantLiteral, tok.Literal)
			assert.Equal(t, test.wantNext, l.char)
		})
	}
}

func TestLexer_readRest(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantLiteral string
		wantNext    rune
	}{
		{name: "Stops at a newline", input: "rest of line\nnext", wantLiteral: "rest of line", wantNext: '\n'},
		{name: "Stops at EOF", input: "rest of line", wantLiteral: "rest of line", wantNext: 0},
		{name: "Trims a trailing carriage return", input: "value\r\nnext", wantLiteral: "value", wantNext: '\n'},
		{name: "Trims every trailing carriage return", input: "value\r\r\nnext", wantLiteral: "value", wantNext: '\n'},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := NewLexer(test.input)
			tok := l.readRest()
			assert.Equal(t, model.LEXER_REST, tok.Type)
			assert.Equal(t, test.wantLiteral, tok.Literal)
			assert.Equal(t, test.wantNext, l.char)
		})
	}
}

func TestLexer_NextToken(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []tokenPair
	}{
		{
			name:  "Title line",
			input: "T My Title\n",
			want: []tokenPair{
				{model.LEXER_TAG, "T"},
				{model.LEXER_REST, "My Title"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "Group line",
			input: "G g1 - Some Label\n",
			want: []tokenPair{
				{model.LEXER_TAG, "G"},
				{model.LEXER_WORD, "g1"},
				{model.LEXER_WORD, "-"},
				{model.LEXER_REST, "Some Label"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "Node line without attributes has no REST token",
			input: "N n1\n",
			want: []tokenPair{
				{model.LEXER_TAG, "N"},
				{model.LEXER_WORD, "n1"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "Edge line with attributes",
			input: "E a b weight=3;approximate=true\n",
			want: []tokenPair{
				{model.LEXER_TAG, "E"},
				{model.LEXER_WORD, "a"},
				{model.LEXER_WORD, "b"},
				{model.LEXER_REST, "weight=3;approximate=true"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "Metadata line",
			input: "M n1 note=looks wrong\n",
			want: []tokenPair{
				{model.LEXER_TAG, "M"},
				{model.LEXER_WORD, "n1"},
				{model.LEXER_REST, "note=looks wrong"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "Blank line between directives is skipped as a bare newline",
			input: "T Title\n\nN n1\n",
			want: []tokenPair{
				{model.LEXER_TAG, "T"},
				{model.LEXER_REST, "Title"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_TAG, "N"},
				{model.LEXER_WORD, "n1"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "Unrecognized tag still lexes as TAG plus REST",
			input: "X something\n",
			want: []tokenPair{
				{model.LEXER_TAG, "X"},
				{model.LEXER_REST, "something"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "A trailing separating space right before EOF leaves no REST token",
			input: "T ",
			want: []tokenPair{
				{model.LEXER_TAG, "T"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "A trailing separating space right before a newline leaves no REST token",
			input: "T \n",
			want: []tokenPair{
				{model.LEXER_TAG, "T"},
				{model.LEXER_NEWLINE, "\n"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "A run of spaces separates two words like one space",
			input: "E a   b",
			want: []tokenPair{
				{model.LEXER_TAG, "E"},
				{model.LEXER_WORD, "a"},
				{model.LEXER_WORD, "b"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "A non-ASCII tag whose low byte is G is an unknown tag",
			input: "Ň a b c",
			want: []tokenPair{
				{model.LEXER_TAG, "Ň"},
				{model.LEXER_REST, "a b c"},
				{model.LEXER_EOF, ""},
			},
		},
		{
			name:  "Spaces where a word is expected are no empty word",
			input: "N  ",
			want:  []tokenPair{{model.LEXER_TAG, "N"}, {model.LEXER_EOF, ""}},
		},
		{
			name:  "Empty input is immediately EOF",
			input: "",
			want:  []tokenPair{{model.LEXER_EOF, ""}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, toPairs(collectTokens(test.input)))
		})
	}
}

func TestLexAttributes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []tokenPair
	}{
		{name: "Empty input yields no tokens", input: "", want: nil},
		{
			name:  "Single valid pair",
			input: "weight=3",
			want: []tokenPair{
				{model.LEXER_KEY, "weight"},
				{model.LEXER_EQUALS, "="},
				{model.LEXER_VALUE, "3"},
			},
		},
		{
			name:  "Multiple valid pairs separated by semicolons",
			input: "weight=3;approximate=true",
			want: []tokenPair{
				{model.LEXER_KEY, "weight"},
				{model.LEXER_EQUALS, "="},
				{model.LEXER_VALUE, "3"},
				{model.LEXER_SEMICOLON, ";"},
				{model.LEXER_KEY, "approximate"},
				{model.LEXER_EQUALS, "="},
				{model.LEXER_VALUE, "true"},
			},
		},
		{
			name:  "A key with no '=' still lexes as a bare KEY",
			input: "bogus",
			want:  []tokenPair{{model.LEXER_KEY, "bogus"}},
		},
		{
			name:  "A value may itself contain '='",
			input: "expr=a=b",
			want: []tokenPair{
				{model.LEXER_KEY, "expr"},
				{model.LEXER_EQUALS, "="},
				{model.LEXER_VALUE, "a=b"},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, toPairs(LexAttributes(test.input, 1)))
		})
	}
}

// FuzzNewLexer checks that the lexer ends on every input and that every token lies inside it.
func FuzzNewLexer(f *testing.F) {
	for _, seed := range []string{"T a b\nN x k=v\n", "G a - b c\nE a b\n", "\n\n", "x", "N  a\r\n"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		n := len([]rune(input))
		l := NewLexer(input)
		for i := 0; i <= 2*n+2; i++ {
			tok := l.NextToken()
			require.LessOrEqual(t, 0, tok.Start)
			require.LessOrEqual(t, tok.Start, tok.End)
			require.LessOrEqual(t, tok.End, n)
			if tok.Type == model.LEXER_EOF {
				return
			}
		}
		require.Fail(t, "the lexer did not reach EOF")
	})
}
