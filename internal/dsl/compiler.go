package dsl

import "slices"

// The compiler walks the tree once and writes bytecode.
//
// It also resolves names. Each variable gets a numbered slot, so at run time a
// variable is an array index instead of a lookup by string. A side effect: an
// unknown or repeated name is now reported before anything runs.
type compiler struct {
	chunk Chunk
	slots map[string]int
}

func compile(program *Program) (*Chunk, error) {
	c := &compiler{slots: map[string]int{}, chunk: Chunk{End: Pos{1, 1}}}
	for _, stmt := range program.Stmts {
		if err := c.statement(stmt); err != nil {
			return nil, err
		}
		c.chunk.End = stmt.Position()
	}
	c.chunk.Slots = len(c.slots)
	return &c.chunk, nil
}

func (c *compiler) emit(pos Pos, op Op, a, b int) {
	c.chunk.Code = append(c.chunk.Code, Instruction{op, a, b, pos})
}

func (c *compiler) constant(pos Pos, v Value) {
	c.chunk.Constants = append(c.chunk.Constants, v)
	c.emit(pos, OpConst, len(c.chunk.Constants)-1, 0)
}

func (c *compiler) statement(stmt Stmt) error {
	switch s := stmt.(type) {
	case *LetStmt:
		if err := c.expression(s.Value); err != nil {
			return err
		}
		if _, exists := c.slots[s.Name]; exists {
			return errorf(s.Pos, "%s is already defined", s.Name)
		}
		// Declared after its value is compiled, so "let x = x" is an error.
		slot := len(c.slots)
		c.slots[s.Name] = slot
		c.chunk.Names = append(c.chunk.Names, s.Name)
		c.emit(s.Pos, OpStore, slot, 0)
		return nil
	case *ExprStmt:
		if err := c.expression(s.Expr); err != nil {
			return err
		}
		// Every expression leaves one value. A statement must leave none, or
		// the stack would grow without end.
		c.emit(s.Pos, OpPop, 0, 0)
		return nil
	}
	return errorf(stmt.Position(), "internal: unknown statement")
}

// expression emits code that leaves exactly one value on the stack.
func (c *compiler) expression(expr Expr) error {
	switch e := expr.(type) {
	case *IntLit:
		c.constant(e.Pos, e.Value)
	case *StringLit:
		c.constant(e.Pos, e.Value)
	case *Name:
		slot, ok := c.slots[e.Name]
		if !ok {
			return errorf(e.Pos, "%s is not defined", e.Name)
		}
		c.emit(e.Pos, OpLoad, slot, 0)
	case *ListLit:
		if err := c.all(e.Items); err != nil {
			return err
		}
		c.emit(e.Pos, OpList, len(e.Items), 0)
	case *Negate:
		if err := c.expression(e.Operand); err != nil {
			return err
		}
		c.emit(e.Pos, OpNegate, 0, 0)
	case *Binary:
		if err := c.all([]Expr{e.Left, e.Right}); err != nil {
			return err
		}
		c.emit(e.Pos, OpBinary, int(e.Op), 0)
	case *Call:
		builtin := slices.Index(builtinNames, e.Callee)
		if builtin < 0 {
			return errorf(e.Pos, "there is no function called %s", e.Callee)
		}
		if err := c.all(e.Args); err != nil {
			return err
		}
		c.emit(e.Pos, OpCall, builtin, len(e.Args))
	default:
		return errorf(expr.Position(), "internal: unknown expression")
	}
	return nil
}

func (c *compiler) all(exprs []Expr) error {
	for _, e := range exprs {
		if err := c.expression(e); err != nil {
			return err
		}
	}
	return nil
}
