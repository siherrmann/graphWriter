package model

// The token types of the lexer.
const (
	// LEXER_EOF marks the end of input.
	LEXER_EOF TokenType = "EOF"
	// LEXER_NEWLINE ends a line.
	LEXER_NEWLINE TokenType = "NEWLINE"
	// LEXER_TAG is the single character that starts a line (T, S, A, G, N, E, D, M). An unknown
	// tag is lexed too; the parser skips its line.
	LEXER_TAG TokenType = "TAG"
	// LEXER_WORD is one space-delimited field after the tag, such as an id.
	LEXER_WORD TokenType = "WORD"
	// LEXER_REST is the remainder of a line after its words: a title, a label, a description or an
	// attribute list.
	LEXER_REST TokenType = "REST"
	// LEXER_KEY is the key of one pair in an attribute list.
	LEXER_KEY TokenType = "ATTR_KEY"
	// LEXER_EQUALS is the "=" between a key and its value.
	LEXER_EQUALS TokenType = "ATTR_EQUALS"
	// LEXER_VALUE is the value of one pair in an attribute list.
	LEXER_VALUE TokenType = "ATTR_VALUE"
	// LEXER_SEMICOLON separates two pairs of an attribute list.
	LEXER_SEMICOLON TokenType = "ATTR_SEMICOLON"
)

// Token is one lexical unit of a document. Line is 1-based; Start and End are rune offsets into
// the input without its carriage returns, so a problem can point back at its place.
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Start   int
	End     int
}

// TokenType is the type of one Token.
type TokenType string
