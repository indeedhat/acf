package acf

import (
	"os"
)

// Parsean icl a byte array into an Ast
func Parse(data []byte) (*Ast, error) {
	p := NewParser(newLexer(string(data)))

	return p.Parse(), nil
}

// ParseString an icl string into an Ast
func ParseString(data string) (*Ast, error) {
	p := NewParser(newLexer(data))

	return p.Parse(), nil
}

// ParseFile parses the contents of a file into an Ast
func ParseFile(path string) (*Ast, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	p := NewParser(newLexer(string(data)))
	return p.Parse(), nil
}
