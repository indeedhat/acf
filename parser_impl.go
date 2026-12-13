package acf

import (
	"slices"
)

func (p *Parser) parseMapBody() map[Node]Node {
	body := make(map[Node]Node)
	closeToken := TknBraceR

	if p.curTokenIs(TknBraceL) {
		p.nextToken()
	}

	if p.curTokenIs(closeToken) {
		return body
	}

	for !p.peekTokenIs(closeToken) {
		if p.curTokenIs(closeToken) {
			break
		}
		k, v := p.parseKeyPair()

		if k == nil || v == nil {
			return body
		}

		body[k] = v
	}

	// advance past closing }

	return body
}

// parseStringNode parses a string literal token as a literal expression
func (p *Parser) parseStringNode() Node {
	return &StringNode{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseMapNode() Node {
	return &MapNode{
		Token:    p.curToken,
		Elements: p.parseMapBody(),
	}
}

func (p *Parser) parseExpression(allowed ...TokenType) Node {
	if len(allowed) > 0 && !slices.Contains(allowed, p.curToken.Type) {
		p.errorf("token type %s is not allowed here", p.curToken.Type)
		return nil
	}

	prefix := p.prefixParsers[p.curToken.Type]
	if prefix == nil {
		p.errorf("no prefix parser found for %s", p.curToken.Type)
		return nil
	}

	return prefix()
}
