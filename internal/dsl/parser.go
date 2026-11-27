package dsl

import (
	"math"
	"strconv"
)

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
	stmts, err := p.statements(EOF, true)
	if err != nil {
		return nil, err
	}
	return &Program{stmts}, nil
}

// statements parses until end, which it leaves unread. top says whether this is
// the top level, the only place a function may be declared.
func (p *parser) statements(end Kind, top bool) ([]Stmt, error) {
	var stmts []Stmt
	for {
		p.skipNewlines()
		if p.peek().Kind == end {
			return stmts, nil
		}
		if p.peek().Kind == Fn && !top {
			return nil, errorf(p.peek().Pos, "functions can only be declared at the top level")
		}
		stmt, err := p.statement()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, stmt)
		if k := p.peek().Kind; k != Newline && k != end {
			return nil, errorf(p.peek().Pos, "expected the end of the line, found %s", p.describe())
		}
	}
}

func (p *parser) skipNewlines() {
	for p.peek().Kind == Newline {
		p.advance()
	}
}

// block parses { statements }.
func (p *parser) block() ([]Stmt, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxNesting {
		return nil, errorf(p.peek().Pos, "blocks are nested too deeply")
	}
	if _, err := p.expect(LBrace); err != nil {
		return nil, err
	}
	stmts, err := p.statements(RBrace, false)
	if err != nil {
		return nil, err
	}
	_, err = p.expect(RBrace)
	return stmts, err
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

// statement chooses a rule by looking at the first token, which is enough in
// this language except to tell an assignment from an expression.
func (p *parser) statement() (Stmt, error) {
	start := node{p.peek().Pos}
	switch p.peek().Kind {
	case Let:
		p.advance()
		name, err := p.expect(Ident)
		if err != nil {
			return nil, err
		}
		var declared *TypeExpr
		if p.peek().Kind == Colon {
			p.advance()
			if declared, err = p.typeExpr(0); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(Assign); err != nil {
			return nil, err
		}
		value, err := p.expression(0)
		return &LetStmt{node: start, Name: name.Text, Type: declared, Value: value}, err
	case If:
		return p.ifStatement()
	case For:
		p.advance()
		name, err := p.expect(Ident)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(In); err != nil {
			return nil, err
		}
		list, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		body, err := p.block()
		return &ForStmt{start, name.Text, list, body}, err
	case Fn:
		return p.function()
	case Return:
		p.advance()
		if k := p.peek().Kind; k == Newline || k == RBrace || k == EOF {
			return &ReturnStmt{start, nil}, nil
		}
		value, err := p.expression(0)
		return &ReturnStmt{start, value}, err
	case Ident:
		if p.tokens[p.at+1].Kind == Assign { // safe: EOF follows any Ident
			name := p.advance()
			p.advance()
			value, err := p.expression(0)
			return &AssignStmt{start, name.Text, value}, err
		}
	}
	expr, err := p.expression(0)
	return &ExprStmt{start, expr}, err
}

func (p *parser) ifStatement() (Stmt, error) {
	p.depth++ // a long "else if" chain nests, so it is bounded too
	defer func() { p.depth-- }()
	if p.depth > maxNesting {
		return nil, errorf(p.peek().Pos, "blocks are nested too deeply")
	}
	start := node{p.advance().Pos}
	cond, err := p.expression(0)
	if err != nil {
		return nil, err
	}
	then, err := p.block()
	if err != nil {
		return nil, err
	}
	stmt := &IfStmt{node: start, Cond: cond, Then: then}
	// "else" may sit on a following line. If there is none, step back, so that
	// the newline still ends the statement.
	mark := p.at
	p.skipNewlines()
	if p.peek().Kind != Else {
		p.at = mark
		return stmt, nil
	}
	p.advance()
	if p.peek().Kind == If {
		nested, err := p.ifStatement()
		if err != nil {
			return nil, err
		}
		stmt.Else = []Stmt{nested}
		return stmt, nil
	}
	stmt.Else, err = p.block()
	return stmt, err
}

func (p *parser) function() (Stmt, error) {
	start := node{p.advance().Pos}
	name, err := p.expect(Ident)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(LParen); err != nil {
		return nil, err
	}
	fn := &FnStmt{node: start, Name: name.Text}
	for p.peek().Kind != RParen {
		param, err := p.expect(Ident)
		if err != nil {
			return nil, err
		}
		declared := Param{Name: param.Text, Pos: param.Pos}
		// The type is optional to the PARSER. The checker insists on it, and can
		// give a better message than "expected :".
		if p.peek().Kind == Colon {
			p.advance()
			if declared.Type, err = p.typeExpr(0); err != nil {
				return nil, err
			}
		}
		fn.Params = append(fn.Params, declared)
		if p.peek().Kind != Comma {
			break
		}
		p.advance()
	}
	if _, err := p.expect(RParen); err != nil {
		return nil, err
	}
	if p.peek().Kind == Arrow {
		p.advance()
		if fn.Result, err = p.typeExpr(0); err != nil {
			return nil, err
		}
	}
	fn.Body, err = p.block()
	return fn, err
}

// typeExpr parses a type such as int or list[list[task]].
func (p *parser) typeExpr(depth int) (*TypeExpr, error) {
	if depth > maxNesting {
		return nil, errorf(p.peek().Pos, "the type is nested too deeply")
	}
	name, err := p.expect(Ident)
	if err != nil {
		return nil, err
	}
	t := &TypeExpr{Name: name.Text, Pos: name.Pos}
	if p.peek().Kind == LBracket {
		p.advance()
		if t.Elem, err = p.typeExpr(depth + 1); err != nil {
			return nil, err
		}
		_, err = p.expect(RBracket)
	}
	return t, err
}

// precedence says how tightly each infix operator binds. Higher binds tighter.
var precedence = map[Kind]int{
	Or: 3, And: 4, Eq: 6, Ne: 6, Lt: 7, Le: 7, Gt: 7, Ge: 7,
	Plus: 10, Minus: 10, Star: 20, Slash: 20, Percent: 20,
}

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
	left, err := p.postfix()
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

// postfix parses an operand followed by any number of [index].
func (p *parser) postfix() (Expr, error) {
	expr, err := p.operand()
	for indexes := 0; err == nil && p.peek().Kind == LBracket; indexes++ {
		if indexes >= maxNesting {
			return nil, errorf(p.peek().Pos, "too many indexes in a row")
		}
		open := p.advance()
		var at Expr
		if at, err = p.expression(0); err == nil {
			_, err = p.expect(RBracket)
			expr = &Index{node{open.Pos}, expr, at}
		}
	}
	return expr, err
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
	case Duration:
		p.advance()
		n, err := strconv.ParseInt(t.Text, 10, 64)
		if err != nil || n > math.MaxInt64/units[t.Unit] {
			return nil, errorf(t.Pos, "the duration %s%s is too large", t.Text, t.Unit)
		}
		return &DurationLit{node{t.Pos}, Millis(n * units[t.Unit])}, nil
	case True, False:
		p.advance()
		return &BoolLit{node{t.Pos}, t.Kind == True}, nil
	case String:
		p.advance()
		return &StringLit{node{t.Pos}, t.Text}, nil
	case Ident:
		p.advance()
		if p.peek().Kind != LParen {
			return &Name{node{t.Pos}, t.Text}, nil
		}
		p.advance()
		return p.call(t)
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
	case Minus, Not:
		p.advance()
		inner, err := p.expression(prefixPrecedence)
		if err != nil {
			return nil, err
		}
		return &Unary{node{t.Pos}, t.Kind, inner}, nil
	}
	return nil, errorf(t.Pos, "expected a value, found %s", p.describe())
}

// call parses the arguments after "name(". Positional ones come first.
func (p *parser) call(name Token) (Expr, error) {
	call := &Call{node: node{name.Pos}, Callee: name.Text}
	seen := map[string]bool{}
	for p.peek().Kind != RParen {
		if p.peek().Kind == Ident && p.tokens[p.at+1].Kind == Colon {
			label := p.advance()
			p.advance()
			if seen[label.Text] {
				return nil, errorf(label.Pos, "%s is given twice", label.Text)
			}
			seen[label.Text] = true
			value, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			call.Named = append(call.Named, NamedArg{label.Text, value, label.Pos})
		} else {
			if len(call.Named) > 0 {
				return nil, errorf(p.peek().Pos, "positional arguments must come before named ones")
			}
			value, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			call.Args = append(call.Args, value)
		}
		if p.peek().Kind != Comma {
			break
		}
		p.advance()
	}
	_, err := p.expect(RParen)
	return call, err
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
