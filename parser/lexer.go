package parser

import (
	"strings"

	"github.com/siherrmann/graphWriter/model"
)

// wordsBeforeRest is how many space-delimited model.LEXER_WORD fields a
// line's tag expects before its trailing model.LEXER_REST -- e.g. "G <id>
// <parent> <label...>" expects 2 words before the label starts. A tag not
// in this map (including every unrecognized tag) expects 0 words: the
// whole remainder of the line is just read as REST so Parser can skip the
// line uniformly, per the language's "unknown lines are skipped" rule.
var wordsBeforeRest = map[byte]int{
	'G': 2, // <id> <parent-or-"-">, then label
	'N': 1, // <id>, then attribute list
	'E': 2, // <from> <to>, then attribute list
	'M': 1, // <node-id>, then metadata list -- see model.Node's own doc comment
	'D': 1, // <node-or-group-id>, then a description -- see model.Node's Description
}

// Lexer performs lexical analysis of one graphWriter document: a sequence
// of newline-separated directive lines, each starting with a single-
// character tag. It tokenizes line-shape (TAG/WORD/REST/NEWLINE/EOF); the
// separate LexAttributes function tokenizes an N/E/A line's REST field
// when Parser needs the "key=value;..." attributes inside it. Mirrors
// validator's parser.Lexer (rune-based, position-tracked, readChar/
// NextToken shape).
type Lexer struct {
	input        []rune
	char         rune
	position     int
	nextPosition int
	line         int

	// atLineStart is true when the next token to produce is a line's
	// leading TAG (or NEWLINE/EOF for a blank line) rather than a WORD/REST
	// continuing the current line.
	atLineStart bool
	// wordsRemaining is how many more model.LEXER_WORD tokens the current
	// line's tag still expects before its REST -- set from
	// wordsBeforeRest when a TAG is read, decremented as WORDs are
	// emitted.
	wordsRemaining int
}

// NewLexer returns a lexer over input, positioned at its first character. Carriage returns are
// dropped: the language is line based, so CRLF documents read like LF ones and no field keeps a
// \r that Write could not reproduce.
func NewLexer(input string) *Lexer {
	l := &Lexer{input: []rune(strings.ReplaceAll(input, "\r", "")), line: 1, atLineStart: true}
	l.readChar()
	return l
}

// readChar advances to the next rune; past the end of input char is 0.
func (l *Lexer) readChar() {
	if l.nextPosition >= len(l.input) {
		l.char = 0
	} else {
		l.char = l.input[l.nextPosition]
	}
	l.position = l.nextPosition
	l.nextPosition++
}

// NextToken returns the next token of the input: a TAG at the start of each line, then as many
// WORDs as the tag expects (wordsBeforeRest), then the REST of the line, a NEWLINE between lines
// and EOF at the end.
func (l *Lexer) NextToken() model.Token {
	if l.char == 0 {
		return model.Token{Type: model.LEXER_EOF, Line: l.line, Start: l.position, End: l.position}
	}

	if l.char == '\n' {
		t := model.Token{Type: model.LEXER_NEWLINE, Literal: "\n", Line: l.line, Start: l.position, End: l.position + 1}
		l.readChar()
		l.line++
		l.atLineStart = true
		l.wordsRemaining = 0
		return t
	}

	if l.atLineStart {
		l.atLineStart = false
		start := l.position
		tag := l.char
		l.readChar()
		l.wordsRemaining = wordsBeforeRest[byte(tag)]
		return model.Token{Type: model.LEXER_TAG, Literal: string(tag), Line: l.line, Start: start, End: start + 1}
	}

	if l.char == ' ' {
		l.readChar()
	}
	// Fields are separated by any run of spaces; only the rest of a line keeps its own leading
	// spaces (a title may start with one).
	for l.wordsRemaining > 0 && l.char == ' ' {
		l.readChar()
	}

	if l.char == 0 {
		return model.Token{Type: model.LEXER_EOF, Line: l.line, Start: l.position, End: l.position}
	}
	if l.char == '\n' {
		return l.NextToken()
	}

	if l.wordsRemaining > 0 {
		l.wordsRemaining--
		return l.readWord()
	}
	return l.readRest()
}

// readWord reads one space-delimited field.
func (l *Lexer) readWord() model.Token {
	start := l.position
	line := l.line
	for l.char != 0 && l.char != ' ' && l.char != '\n' {
		l.readChar()
	}
	return model.Token{Type: model.LEXER_WORD, Literal: string(l.input[start:l.position]), Line: line, Start: start, End: l.position}
}

// readRest reads everything up to the end of the line.
func (l *Lexer) readRest() model.Token {
	start := l.position
	line := l.line
	for l.char != 0 && l.char != '\n' {
		l.readChar()
	}
	end := l.position
	literal := string(l.input[start:end])
	return model.Token{Type: model.LEXER_REST, Literal: literal, Line: line, Start: start, End: end}
}

// LexAttributes splits the attribute list of a line ("key=value;key=value") into KEY, EQUALS,
// VALUE and SEMICOLON tokens. A value keeps everything after the first "=", so it may contain
// "=" itself; keys are trimmed.
func LexAttributes(s string, line int) []model.Token {
	var tokens []model.Token
	for _, part := range strings.Split(s, ";") {
		if len(tokens) > 0 {
			tokens = append(tokens, model.Token{Type: model.LEXER_SEMICOLON, Literal: ";", Line: line})
		}
		if strings.TrimSpace(part) == "" {
			continue
		}
		key, value, found := strings.Cut(part, "=")
		tokens = append(tokens, model.Token{Type: model.LEXER_KEY, Literal: strings.TrimSpace(key), Line: line})
		if found {
			tokens = append(tokens, model.Token{Type: model.LEXER_EQUALS, Literal: "=", Line: line})
			tokens = append(tokens, model.Token{Type: model.LEXER_VALUE, Literal: value, Line: line})
		}
	}
	return tokens
}
