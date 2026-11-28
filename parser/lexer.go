package parser

import (
	"strings"

	"github.com/siherrmann/graphWriter/model"
)

// wordsBeforeRest is how many words a line's tag expects before the rest of the line. Any other
// tag expects none, so its whole line is one REST the parser can skip.
var wordsBeforeRest = map[byte]int{
	'G': 2, // <id> <parent-or-"-">, then the label
	'N': 1, // <id>, then the attribute list
	'E': 2, // <from> <to>, then the attribute list
	'M': 1, // <node-id>, then the metadata list
	'D': 1, // <node-or-group-id>, then the description
}

// Lexer cuts a document into the tokens of its lines: TAG, WORDs, REST, NEWLINE and EOF.
// LexAttributes splits a REST that holds an attribute list further.
type Lexer struct {
	input        []rune
	char         rune
	position     int
	nextPosition int
	line         int

	// atLineStart is true while the next token is a line's TAG.
	atLineStart bool
	// wordsRemaining is how many WORDs the current line still expects before its REST.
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
