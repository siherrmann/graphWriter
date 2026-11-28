package model

// The token types of the lexer.
const (
	// LEXER_ILLEGAL is a character the lexer doesn't know what to do with.
	LEXER_ILLEGAL TokenType = "ILLEGAL"
	// LEXER_EOF marks the end of input.
	LEXER_EOF TokenType = "EOF"
	// LEXER_NEWLINE separates one directive line from the next.
	LEXER_NEWLINE TokenType = "NEWLINE"
	// LEXER_TAG is a line's leading directive tag: one of T, S, A, G, N, E
	// (see parser.knownTags). An unrecognized single-character tag is still
	// lexed as LEXER_TAG -- Parser decides whether to act on it or skip the
	// line, per the language's "unrecognized lines are skipped" rule.
	LEXER_TAG TokenType = "TAG"
	// LEXER_WORD is one space-delimited field before a line's trailing rest
	// -- e.g. G's <id>/<parent>, N's <id>, E's <from>/<to>.
	LEXER_WORD TokenType = "WORD"
	// LEXER_REST is everything remaining on a line after its fixed leading
	// fields: T/S's title/subtitle text, G's label, or N/E's raw
	// "key=value;key=value" attribute-list text (further split by
	// LexAttributes into LEXER_KEY/LEXER_EQUALS/LEXER_VALUE/LEXER_SEMICOLON).
	LEXER_REST TokenType = "REST"
	// LEXER_KEY is one attribute name inside a "key=value;..." attribute
	// list (N/E's trailing field, or A's whole rest-of-line).
	LEXER_KEY TokenType = "ATTR_KEY"
	// LEXER_EQUALS is the "=" separating an attribute key from its value.
	LEXER_EQUALS TokenType = "ATTR_EQUALS"
	// LEXER_VALUE is one attribute value inside an attribute list.
	LEXER_VALUE TokenType = "ATTR_VALUE"
	// LEXER_SEMICOLON separates one key=value pair from the next.
	LEXER_SEMICOLON TokenType = "ATTR_SEMICOLON"
)

// Token is one lexical unit produced by parser.Lexer. Line is the 1-based
// line, Start/End are rune offsets into the input without its carriage returns
// (see parser.NewLexer), kept so a problem can point back at where it came from.
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Start   int
	End     int
}

// TokenType is the type of one Token.
type TokenType string
