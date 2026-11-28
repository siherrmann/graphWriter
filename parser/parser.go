// Package parser reads the graphWriter text language: a lexer that cuts a document into directive
// lines and their fields, a parser that builds a model.Graph from them, and the escaping that
// keeps multi-line descriptions on one line.
package parser

import (
	"errors"
	"fmt"
	"strings"

	"github.com/siherrmann/graphWriter/model"
)

// Parser holds a Lexer, collected errors, and the current/peek tokens.
// Parser methods iterate through tokens and build a model.Graph directly
// -- unlike validator's boolean-expression grammar, graphWriter's grammar
// is flat (one directive per line), so there's no separate AST layer
// between tokens and the result. Mirrors validator's parser.Parser shape
// otherwise (NewParser/nextToken/Errors/parseError).
type Parser struct {
	lexer        *Lexer
	errors       []string
	currentToken model.Token
	peekToken    model.Token
}

// NewParser returns a parser; one parser can parse several documents one after the other.
func NewParser() *Parser {
	return &Parser{}
}

// Parse reads text into a model.Graph. Unknown directive lines are skipped; malformed ones are
// collected and returned together as one error wrapping model.ErrInvalid, with the graph parsed
// from the well-formed lines.
func (p *Parser) Parse(text string) (model.Graph, error) {
	p.errors = nil
	p.lexer = NewLexer(text)
	p.nextToken()
	p.nextToken()

	var g model.Graph
	for !p.currentTokenTypeIs(model.LEXER_EOF) {
		switch p.currentToken.Type {
		case model.LEXER_NEWLINE:
			p.nextToken()
		case model.LEXER_TAG:
			p.parseLine(&g)
		default:
			p.parseError(fmt.Sprintf("line %d: unexpected %q, expected a directive tag", p.currentToken.Line, p.currentToken.Literal))
			p.finishLine()
		}
	}

	if len(p.errors) > 0 {
		return g, fmt.Errorf("%w: %s", model.ErrInvalid, p.Errors())
	}
	return g, nil
}

// nextToken advances the current and the peek token by one.
func (p *Parser) nextToken() {
	p.currentToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

// currentTokenTypeIs reports whether the current token has type t.
func (p *Parser) currentTokenTypeIs(t model.TokenType) bool {
	return p.currentToken.Type == t
}

// parseLine parses one directive line starting at its TAG into g and moves past the line. D and
// M lines refer to nodes and groups declared above them.
func (p *Parser) parseLine(g *model.Graph) {
	tag := p.currentToken.Literal
	line := p.currentToken.Line
	p.nextToken()

	switch tag {
	case "T":
		g.Title = p.consumeRest()
	case "S":
		g.Subtitle = p.consumeRest()
	case "A":
		rest := p.consumeRest()
		key, value, ok := strings.Cut(rest, "=")
		if !ok || key == "" {
			p.parseError(fmt.Sprintf("line %d: malformed graph attribute %q, expected key=value", line, rest))
			break
		}
		if g.Attributes == nil {
			g.Attributes = map[string]string{}
		}
		g.Attributes[key] = value
	case "G":
		id, idOk := p.consumeWord()
		parent, parentOk := p.consumeWord()
		label := p.consumeRest()
		if !idOk || !parentOk {
			p.parseError(fmt.Sprintf(`line %d: malformed G directive, expected "G <id> <parent-or-"-"> <label>"`, line))
			break
		}
		if p.declared(g, id, line) {
			break
		}
		g.Groups = append(g.Groups, model.Group{ID: id, Parent: dashToEmpty(parent), Label: label})
	case "N":
		id, ok := p.consumeWord()
		attrsText := p.consumeRest()
		if !ok {
			p.parseError(fmt.Sprintf(`line %d: malformed N directive, expected "N <id> [key=value;...]"`, line))
			break
		}
		if p.declared(g, id, line) {
			break
		}
		attrs, err := parseAttributeList(attrsText, line)
		if err != nil {
			p.parseError(err.Error())
		}
		g.Nodes = append(g.Nodes, model.Node{ID: id, Attributes: attrs})
	case "E":
		from, fromOk := p.consumeWord()
		to, toOk := p.consumeWord()
		attrsText := p.consumeRest()
		if !fromOk || !toOk {
			p.parseError(fmt.Sprintf(`line %d: malformed E directive, expected "E <from> <to> [key=value;...]"`, line))
			break
		}
		attrs, err := parseAttributeList(attrsText, line)
		if err != nil {
			p.parseError(err.Error())
		}
		g.Edges = append(g.Edges, model.Edge{From: from, To: to, Attributes: attrs})
	case "D":
		id, ok := p.consumeWord()
		text := UnescapeText(p.consumeRest())
		if !ok {
			p.parseError(fmt.Sprintf(`line %d: malformed D directive, expected "D <id> <description>"`, line))
			break
		}
		if node := findNode(g, id); node != nil {
			node.Description = text
			break
		}
		if group := findGroup(g, id); group != nil {
			group.Description = text
			break
		}
		p.parseError(fmt.Sprintf("line %d: D directive references unknown node or group %q", line, id))
	case "M":
		id, ok := p.consumeWord()
		metaText := p.consumeRest()
		if !ok {
			p.parseError(fmt.Sprintf(`line %d: malformed M directive, expected "M <node-id> [key=value;...]"`, line))
			break
		}
		node := findNode(g, id)
		if node == nil {
			p.parseError(fmt.Sprintf("line %d: M directive references unknown node %q", line, id))
			break
		}
		meta, err := parseAttributeList(metaText, line)
		if err != nil {
			p.parseError(err.Error())
		}
		if len(meta) > 0 {
			if node.Metadata == nil {
				node.Metadata = map[string]string{}
			}
			for k, v := range meta {
				node.Metadata[k] = v
			}
		}
	default:

		p.consumeRest()
	}

	p.finishLine()
}

// declared reports, as a parse error, an id that a node or group of g already has: D and M lines
// name their target by id alone, so a second declaration would make them ambiguous.
func (p *Parser) declared(g *model.Graph, id string, line int) bool {
	if findNode(g, id) == nil && findGroup(g, id) == nil {
		return false
	}
	p.parseError(fmt.Sprintf("line %d: id %q is already declared", line, id))
	return true
}

// consumeWord returns the current WORD and advances, or false when the current token is none.
func (p *Parser) consumeWord() (string, bool) {
	if !p.currentTokenTypeIs(model.LEXER_WORD) {
		return "", false
	}
	s := p.currentToken.Literal
	p.nextToken()
	return s, true
}

// consumeRest returns the current REST and advances, or "" when the current token is none.
func (p *Parser) consumeRest() string {
	if !p.currentTokenTypeIs(model.LEXER_REST) {
		return ""
	}
	s := p.currentToken.Literal
	p.nextToken()
	return s
}

// finishLine skips whatever is left of the current line, including its NEWLINE.
func (p *Parser) finishLine() {
	for !p.currentTokenTypeIs(model.LEXER_NEWLINE) && !p.currentTokenTypeIs(model.LEXER_EOF) {
		p.nextToken()
	}
	if p.currentTokenTypeIs(model.LEXER_NEWLINE) {
		p.nextToken()
	}
}

// parseError records one problem; Parse keeps going so it can report every malformed line at once.
func (p *Parser) parseError(msg string) {
	p.errors = append(p.errors, msg)
}

// Errors returns the problems of the last Parse, joined with "; ", or "" when there were none.
func (p *Parser) Errors() string {
	return strings.Join(p.errors, "; ")
}

// parseAttributeList parses the attribute list of a line into a map. Empty keys and keys without
// a value are errors; the well-formed pairs are returned with them.
func parseAttributeList(s string, line int) (map[string]string, error) {
	tokens := LexAttributes(s, line)
	if len(tokens) == 0 {
		return nil, nil
	}

	attrs := make(map[string]string, (len(tokens)+1)/2)
	var errs []string
	for i := 0; i < len(tokens); {
		if tokens[i].Type != model.LEXER_KEY {
			i++
			continue
		}
		key := tokens[i].Literal
		i++
		if key == "" {
			errs = append(errs, fmt.Sprintf("line %d: empty attribute key", line))
		}
		if i+1 < len(tokens) && tokens[i].Type == model.LEXER_EQUALS && tokens[i+1].Type == model.LEXER_VALUE {
			attrs[key] = tokens[i+1].Literal
			i += 2
		} else if key != "" {
			errs = append(errs, fmt.Sprintf("line %d: attribute %q has no value, expected key=value", line, key))
		}
		for i < len(tokens) && tokens[i].Type != model.LEXER_SEMICOLON {
			i++
		}
		if i < len(tokens) {
			i++
		}
	}

	if len(errs) > 0 {
		return attrs, errors.New(strings.Join(errs, "; "))
	}
	return attrs, nil
}

// dashToEmpty reads the "-" placeholder of a group parent as "" (top-level).
func dashToEmpty(s string) string {
	if s == "-" {
		return ""
	}
	return s
}

// findNode returns the first node of g with the given id, or nil.
func findNode(g *model.Graph, id string) *model.Node {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return &g.Nodes[i]
		}
	}
	return nil
}

// findGroup returns the first group of g with the given id, or nil.
func findGroup(g *model.Graph, id string) *model.Group {
	for i := range g.Groups {
		if g.Groups[i].ID == id {
			return &g.Groups[i]
		}
	}
	return nil
}

// EscapeText makes multi-line text fit on one line: a backslash becomes `\\`, a newline `\n`,
// and carriage returns are dropped. UnescapeText reverses it.
func EscapeText(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, "\n", `\n`)
}

// UnescapeText reverses EscapeText: `\n` becomes a newline and `\\` a backslash; any other
// backslash is kept as it is.
func UnescapeText(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				sb.WriteByte('\n')
				i++
				continue
			case '\\':
				sb.WriteByte('\\')
				i++
				continue
			}
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}
