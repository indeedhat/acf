package acf

import (
	"bytes"
)

type Lexer struct {
	input string
	// current position of input (position of char)
	pos int
	// current reading pos (char + 1)
	readPos int
	// current char under exam
	char byte

	// line of the input
	line int
	// cursor pos on current line
	linePos int
}

// newLexer creates a new Lexer instance with the provided input string
func newLexer(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()

	return l
}

func (l *Lexer) NextToken() Token {
	defer l.readChar()
	l.consumeWhitespace()

	switch l.char {
	case '{':
		return l.token(TknBraceL, string(l.char))

	case '}':
		return l.token(TknBraceR, string(l.char))

	case '"':
		str := l.readStringLiteral(l.char)
		if str == nil {
			return l.token(TknIllegal, string(l.char))
		}
		return l.token(TknString, *str)

	case 0:
		return Token{Type: TknEOF}

	default:
		return l.token(TknIllegal, string(l.char))
	}
}

// New initializes a new token
func (l *Lexer) token(tokenType TokenType, char string) Token {
	return Token{
		Type:    tokenType,
		Literal: char,
		Line:    l.line,
		Pos:     l.linePos - len(char),
	}
}

// readChar reads the next char in the input string
func (l *Lexer) readChar() {
	if l.readPos >= len(l.input) {
		l.char = 0
	} else {
		l.char = l.input[l.readPos]
	}

	l.pos = l.readPos
	l.readPos++
	l.linePos++
}

// readChar reads the next char in the input string
func (l *Lexer) peekChar() byte {
	if l.readPos >= len(l.input) {
		return 0
	}

	return l.input[l.readPos]
}

// consumeWhitespace keeps reading characters until the current char is not a valid whitespace character
func (l *Lexer) consumeWhitespace() {
	for l.char == ' ' || l.char == '\t' || l.char == '\n' || l.char == '\r' {
		if l.char == '\n' {
			l.line++
			l.linePos = 0
		}
		l.readChar()
	}
}

// readStringLiteral reads a string literal
// this will only accept double quoted strings and can have double quotes escaped with a \
func (l *Lexer) readStringLiteral(terminator byte) *string {
	var buf bytes.Buffer

	for {
		char := l.input[l.pos]
		peekChar := l.peekChar()
		// if we dont find a closing " then its an invalid string
		if peekChar == 0 {
			return nil
		}

		if char != '\\' || peekChar != '"' {
			buf.WriteString(string(char))
		}

		l.readChar()
		if peekChar == terminator && char != '\\' {
			break
		}
	}

	// skip final "
	if l.peekChar() == terminator {
		l.readChar()
	}

	// dont include the " on each side in the strings value
	str := buf.String()[1:]
	return &str
}
