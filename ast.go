package acf

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
)

// Node creates the shape for an Ast node
type Node interface {
	TokenLiteral() string
	String() string
	Tkn() Token
	Find(...string) Node
}

// Ast contains the Abstract Syntax Tree of an icl ducument
type Ast struct {
	Nodes map[Node]Node
}

// Find implements [Node].
func (n *Ast) Find(key ...string) Node {
	if len(key) == 0 {
		return nil
	}

	for k, v := range n.Nodes {
		if k.TokenLiteral() != key[0] {
			continue
		}

		if len(key) == 1 {
			return v
		} else {
			return v.Find(key[1:]...)
		}
	}

	return nil
}

func (n *Ast) FindString(key ...string) string {
	found := n.Find(key...)
	if found == nil {
		return ""
	}

	if found.Tkn().Type == TknString {
		return found.TokenLiteral()
	}

	return found.String()
}

// String implements Node
func (n *Ast) String() string {
	var buf bytes.Buffer

	for k, stmt := range n.Nodes {
		fmt.Fprintf(&buf, "%s  %s\n", k.String(), stmt.String())
	}

	return buf.String()
}

// Bytes returns the byte array representaiton of the output icl string
func (n *Ast) Bytes() []byte {
	var buf bytes.Buffer

	for _, stmt := range n.Nodes {
		fmt.Fprintln(&buf, stmt.String())
	}

	return buf.Bytes()
}

// TokenLiteral implements Node
func (n *Ast) TokenLiteral() string {
	return ""
}

func (n *Ast) Tkn() Token {
	return Token{
		Type: TknBraceL,
	}
}

var _ Node = (*Ast)(nil)

type StringNode struct {
	Token Token
	Value string
}

// Find implements [Node].
func (n *StringNode) Find(...string) Node {
	return nil
}

// String implements Node
func (n *StringNode) String() string {
	return strconv.Quote(n.Value)
}

// TokenNode implements Node
func (n *StringNode) TokenLiteral() string {
	return n.Token.Literal
}

func (n *StringNode) Tkn() Token {
	return n.Token
}

var _ Node = (*StringNode)(nil)

type MapNode struct {
	Token    Token
	Elements map[Node]Node
}

// Find implements [Node].
func (n *MapNode) Find(key ...string) Node {
	if len(key) == 0 {
		return nil
	}

	for k, v := range n.Elements {
		if k.TokenLiteral() != key[0] {
			continue
		}

		if len(key) == 1 {
			return v
		} else {
			return v.Find(key[1:]...)
		}
	}

	return nil
}

// String implements Node
func (n *MapNode) String() string {
	var buf bytes.Buffer

	if len(n.Elements) == 0 {
		return "\n{\n}"
	}

	buf.WriteString("\n{\n")

	keys := make([]Node, 0, len(n.Elements))
	for key := range n.Elements {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].String() < keys[j].String()
	})

	w := tabwriter.NewWriter(&buf, 0, 4, 2, ' ', 0)

	for _, key := range keys {
		fmt.Fprint(w, indent(fmt.Sprintf("%s\t%s", key.String(), n.Elements[key].String()))+"\n")
	}

	w.Flush()

	buf.WriteString("}")

	return buf.String()
}

// TokenLiteral implements Node
func (n *MapNode) TokenLiteral() string {
	return n.Token.Literal
}
func (n *MapNode) Tkn() Token {
	return n.Token
}

var _ Node = (*MapNode)(nil)

func indent(s string) string {
	if strings.Contains(s, "\n") {
		parts := strings.Split(s, "\n")
		s = strings.Join(parts, "\n    ")
		// return s
	}

	return "    " + s
}
