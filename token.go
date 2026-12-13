package acf

type TokenType string

const (
	TknString TokenType = "STRING"

	TknBraceL TokenType = "{"
	TknBraceR TokenType = "}"

	TknIllegal TokenType = "ILLEGAL"
	TknEOF     TokenType = "EOF"
)

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Pos     int
}
