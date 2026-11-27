package dsl

import "strconv"

// maxNesting bounds how deeply expressions may nest. A recursive parser given
// 100,000 opening brackets would otherwise exhaust the stack.
const maxNesting = 200

type parser struct {
	tokens []Token
	at     int
	depth  int
}

// Parse turns source text into a syntax tree.
//
// Statements are parsed by recursive descent, one function per rule.
// Expressions use Pratt parsing, which handles precedence with a table instead
// of one function per level.
func Parse(source string) (*Program, error) {
	tokens, err := lex(source)
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	program := &Program{}
	for {
		for p.peek().Kind == Newline {
			p.advance()
		}
		if p.peek().Kind == EOF {
			return program, nil
		}
		stmt, err := p.statement()
		if err != nil {
			return nil, err
		}
		program.Stmts = append(program.Stmts, stmt)
		if k := p.peek().Kind; k != Newline && k != EOF {
			return nil, errorf(p.peek().Pos, "expected the end of the line, found %s", p.describe())
		}
	}
}

func (p *parser) peek() Token { return p.tokens[p.at] }

// advance returns the current token and moves on. It never passes EOF.
func (p *parser) advance() Token {
	t := p.tokens[p.at]
	if t.Kind != EOF {
		p.at++
	}
	return t
}

func (p *parser) describe() string {
	t := p.peek()
	if t.Kind == Ident || t.Kind == Int {
		return strconv.Quote(t.Text)
	}
	return t.Kind.String()
}

func (p *parser) expect(kind Kind) (Token, error) {
	if p.peek().Kind != kind {
		return Token{}, errorf(p.peek().Pos, "expected %s, found %s", kind, p.describe())
	}
	return p.advance(), nil
}

func (p *parser) statement() (Stmt, error) {
	start := p.peek().Pos
	if p.peek().Kind == Let {
		p.advance()
		name, err := p.expect(Ident)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(Assign); err != nil {
			return nil, err
		}
		value, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		return &LetStmt{node{start}, name.Text, value}, nil
	}
	expr, err := p.expression(0)
	if err != nil {
		return nil, err
	}
	return &ExprStmt{node{start}, expr}, nil
}

// precedence says how tightly each infix operator binds. Higher binds tighter.
var precedence = map[Kind]int{Plus: 10, Minus: 10, Star: 20, Slash: 20}

const prefixPrecedence = 30

// expression parses operators that bind more tightly than min. This is the
// whole of Pratt parsing:
//
//  1. parse one operand;
//  2. while the next operator binds more tightly than min, take it, and parse
//     its right side with that operator's own precedence as the new min.
//
// Using "more tightly than", not "at least as", makes operators of equal
// precedence group to the left: 8 - 3 - 1 is (8 - 3) - 1.
func (p *parser) expression(min int) (Expr, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxNesting {
		return nil, errorf(p.peek().Pos, "the expression is nested too deeply")
	}
	left, err := p.operand()
	if err != nil {
		return nil, err
	}
	// A long chain such as 1+1+1+... builds a deep tree without recursing here,
	// so it needs its own bound: later stages walk the tree recursively.
	for chain := 0; ; chain++ {
		op := p.peek()
		binding, ok := precedence[op.Kind]
		if !ok || binding <= min {
			return left, nil
		}
		if chain >= maxNesting {
			return nil, errorf(op.Pos, "too many operators in one expression")
		}
		p.advance()
		right, err := p.expression(binding)
		if err != nil {
			return nil, err
		}
		left = &Binary{node{op.Pos}, op.Kind, left, right}
	}
}

// operand parses what can stand where a value is expected.
func (p *parser) operand() (Expr, error) {
	t := p.peek()
	switch t.Kind {
	case Int:
		p.advance()
		v, err := strconv.ParseInt(t.Text, 10, 64)
		if err != nil {
			return nil, errorf(t.Pos, "the number %s is too large", t.Text)
		}
		return &IntLit{node{t.Pos}, v}, nil
	case String:
		p.advance()
		return &StringLit{node{t.Pos}, t.Text}, nil
	case Ident:
		p.advance()
		if p.peek().Kind != LParen {
			return &Name{node{t.Pos}, t.Text}, nil
		}
		p.advance()
		args, err := p.list(RParen)
		if err != nil {
			return nil, err
		}
		return &Call{node{t.Pos}, t.Text, args}, nil
	case LBracket:
		p.advance()
		items, err := p.list(RBracket)
		if err != nil {
			return nil, err
		}
		return &ListLit{node{t.Pos}, items}, nil
	case LParen:
		p.advance()
		inner, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		_, err = p.expect(RParen)
		return inner, err
	case Minus:
		p.advance()
		inner, err := p.expression(prefixPrecedence)
		if err != nil {
			return nil, err
		}
		return &Negate{node{t.Pos}, inner}, nil
	}
	return nil, errorf(t.Pos, "expected a value, found %s", p.describe())
}

// list parses comma-separated expressions up to end. A trailing comma is fine.
func (p *parser) list(end Kind) ([]Expr, error) {
	var items []Expr
	for p.peek().Kind != end {
		item, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		if p.peek().Kind != Comma {
			break
		}
		p.advance()
	}
	_, err := p.expect(end)
	return items, err
}
