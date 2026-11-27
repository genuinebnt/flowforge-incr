package dsl

import "slices"

// The compiler walks the tree once and writes bytecode.
//
// It also resolves names. Each variable gets a numbered slot, so at run time a
// variable is an array index instead of a lookup by string. A side effect:
// unknown and repeated names are reported before anything runs.

// block is the names declared in one { }.
type block struct {
	slots map[string]int
	outer *block
}

func (b *block) lookup(name string) (int, bool) {
	for ; b != nil; b = b.outer {
		if slot, ok := b.slots[name]; ok {
			return slot, true
		}
	}
	return 0, false
}

type compiler struct {
	chunk *Chunk
	// fn is the function being compiled, and scope its innermost block.
	fn    *Function
	scope *block
	// globals is the outermost block of the top level. A function can read what
	// is in it at the time the function is compiled, which is exactly what has
	// been declared above it.
	globals   *block
	functions map[string]int
}

func compile(program *Program) (*Chunk, error) {
	main := &Function{Name: "main"}
	globals := &block{slots: map[string]int{}}
	c := &compiler{
		chunk: &Chunk{Functions: []*Function{main}, End: Pos{1, 1}},
		fn:    main, scope: globals, globals: globals, functions: map[string]int{},
	}
	for _, stmt := range program.Stmts {
		if err := c.statement(stmt); err != nil {
			return nil, err
		}
		c.chunk.End = stmt.Position()
	}
	return c.chunk, nil
}

func (c *compiler) emit(pos Pos, op Op, a, b int) int {
	c.fn.Code = append(c.fn.Code, Instruction{op, a, b, pos})
	return len(c.fn.Code) - 1
}

// here is the index the next instruction will have. A forward jump is emitted
// with no target and patched once the target is known.
func (c *compiler) here() int { return len(c.fn.Code) }

func (c *compiler) constant(pos Pos, v Value) {
	c.chunk.Constants = append(c.chunk.Constants, v)
	c.emit(pos, OpConst, len(c.chunk.Constants)-1, 0)
}

// slot reserves a local slot without a name the program can use.
func (c *compiler) slot(label string) int {
	c.fn.Names = append(c.fn.Names, label)
	c.fn.Slots++
	return c.fn.Slots - 1
}

func (c *compiler) taken(name string) bool {
	_, local := c.scope.lookup(name)
	_, global := c.globals.lookup(name)
	_, function := c.functions[name]
	// A top-level block's chain already ends in the globals; a function's does
	// not, hence the second look.
	return local || global || function || slices.Contains(builtinNames, name)
}

func (c *compiler) declare(pos Pos, name string) (int, error) {
	if c.taken(name) {
		return 0, errorf(pos, "%s is already defined", name)
	}
	slot := c.slot(name)
	c.scope.slots[name] = slot
	return slot, nil
}

func (c *compiler) block(stmts []Stmt) error {
	c.scope = &block{map[string]int{}, c.scope}
	defer func() { c.scope = c.scope.outer }()
	for _, stmt := range stmts {
		if err := c.statement(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (c *compiler) statement(stmt Stmt) error {
	switch s := stmt.(type) {
	case *LetStmt:
		if err := c.expression(s.Value); err != nil {
			return err
		}
		// Declared after its value is compiled, so "let x = x" is an error.
		slot, err := c.declare(s.Pos, s.Name)
		if err != nil {
			return err
		}
		c.emit(s.Pos, OpStore, slot, 0)
	case *AssignStmt:
		if err := c.expression(s.Value); err != nil {
			return err
		}
		slot, ok := c.scope.lookup(s.Name)
		if !ok {
			if _, global := c.globals.lookup(s.Name); global {
				return errorf(s.Pos, "a function cannot change the outer variable %s", s.Name)
			}
			return errorf(s.Pos, "%s is not defined", s.Name)
		}
		c.emit(s.Pos, OpStore, slot, 0)
	case *ExprStmt:
		if err := c.expression(s.Expr); err != nil {
			return err
		}
		// Every expression leaves one value. A statement must leave none, or
		// the stack would grow without end.
		c.emit(s.Pos, OpPop, 0, 0)
	case *IfStmt:
		//	cond; jumpifnot ELSE; then...; jump END; ELSE: else...; END:
		if err := c.expression(s.Cond); err != nil {
			return err
		}
		toElse := c.emit(s.Cond.Position(), OpJumpIfNot, 0, 0)
		if err := c.block(s.Then); err != nil {
			return err
		}
		toEnd := c.emit(s.Pos, OpJump, 0, 0)
		c.fn.Code[toElse].A = c.here()
		if err := c.block(s.Else); err != nil {
			return err
		}
		c.fn.Code[toEnd].A = c.here()
	case *ForStmt:
		//	list; itercheck; store L; 0; store L+1
		//	TOP: next L else END; store var; body...; jump TOP; END:
		if err := c.expression(s.List); err != nil {
			return err
		}
		c.emit(s.Pos, OpIterCheck, 0, 0)
		list := c.slot("(list)")
		c.slot("(position)")
		c.emit(s.Pos, OpStore, list, 0)
		c.constant(s.Pos, int64(0))
		c.emit(s.Pos, OpStore, list+1, 0)
		top := c.emit(s.Pos, OpNext, list, 0)
		c.scope = &block{map[string]int{}, c.scope}
		variable, err := c.declare(s.Pos, s.Var)
		if err == nil {
			c.emit(s.Pos, OpStore, variable, 0)
			err = c.block(s.Body)
		}
		c.scope = c.scope.outer
		if err != nil {
			return err
		}
		c.emit(s.Pos, OpJump, top, 0)
		c.fn.Code[top].B = c.here()
	case *FnStmt:
		return c.function(s)
	case *ReturnStmt:
		if c.fn == c.chunk.Functions[0] {
			return errorf(s.Pos, "return is only allowed inside a function")
		}
		if s.Value == nil {
			c.emit(s.Pos, OpNothing, 0, 0)
		} else if err := c.expression(s.Value); err != nil {
			return err
		}
		c.emit(s.Pos, OpReturn, 0, 0)
	default:
		return errorf(stmt.Position(), "internal: unknown statement")
	}
	return nil
}

func (c *compiler) function(s *FnStmt) error {
	if c.taken(s.Name) {
		return errorf(s.Pos, "%s is already defined", s.Name)
	}
	fn := &Function{Name: s.Name, Params: len(s.Params)}
	// Registered before its body, so that it can call itself.
	c.functions[s.Name] = len(c.chunk.Functions)
	c.chunk.Functions = append(c.chunk.Functions, fn)

	outerFn, outerScope := c.fn, c.scope
	c.fn, c.scope = fn, &block{slots: map[string]int{}}
	defer func() { c.fn, c.scope = outerFn, outerScope }()
	for _, p := range s.Params {
		if _, err := c.declare(p.Pos, p.Name); err != nil {
			return err
		}
	}
	if err := c.block(s.Body); err != nil {
		return err
	}
	// Falling off the end returns nothing.
	c.emit(s.Pos, OpNothing, 0, 0)
	c.emit(s.Pos, OpReturn, 0, 0)
	return nil
}

// expression emits code that leaves exactly one value on the stack.
func (c *compiler) expression(expr Expr) error {
	switch e := expr.(type) {
	case *IntLit:
		c.constant(e.Pos, e.Value)
	case *DurationLit:
		c.constant(e.Pos, e.Value)
	case *StringLit:
		c.constant(e.Pos, e.Value)
	case *BoolLit:
		c.constant(e.Pos, e.Value)
	case *Name:
		if slot, ok := c.scope.lookup(e.Name); ok {
			c.emit(e.Pos, OpLoad, slot, 0)
		} else if slot, ok := c.globals.lookup(e.Name); ok {
			c.emit(e.Pos, OpLoadGlobal, slot, 0)
		} else {
			return errorf(e.Pos, "%s is not defined", e.Name)
		}
	case *ListLit:
		if err := c.all(e.Items...); err != nil {
			return err
		}
		c.emit(e.Pos, OpList, len(e.Items), 0)
	case *Unary:
		if err := c.expression(e.Operand); err != nil {
			return err
		}
		c.emit(e.Pos, OpUnary, int(e.Op), 0)
	case *Index:
		if err := c.all(e.List, e.At); err != nil {
			return err
		}
		c.emit(e.Pos, OpIndex, 0, 0)
	case *Binary:
		if e.Op == And || e.Op == Or {
			//	left; bool; shortcut END; pop; right; bool; END:
			if err := c.expression(e.Left); err != nil {
				return err
			}
			c.emit(e.Pos, OpBool, 0, 0)
			decides := 0
			if e.Op == Or {
				decides = 1
			}
			shortcut := c.emit(e.Pos, OpShortcut, 0, decides)
			c.emit(e.Pos, OpPop, 0, 0)
			if err := c.expression(e.Right); err != nil {
				return err
			}
			c.emit(e.Pos, OpBool, 0, 0)
			c.fn.Code[shortcut].A = c.here()
			return nil
		}
		if err := c.all(e.Left, e.Right); err != nil {
			return err
		}
		c.emit(e.Pos, OpBinary, int(e.Op), 0)
	case *Call:
		return c.call(e)
	default:
		return errorf(expr.Position(), "internal: unknown expression")
	}
	return nil
}

func (c *compiler) call(e *Call) error {
	if err := c.all(e.Args...); err != nil {
		return err
	}
	s := shape{name: e.Callee, positional: len(e.Args)}
	for _, n := range e.Named {
		if err := c.expression(n.Value); err != nil {
			return err
		}
		s.named = append(s.named, n.Name)
	}
	if slices.Contains(builtinNames, e.Callee) {
		c.chunk.shapes = append(c.chunk.shapes, s)
		c.emit(e.Pos, OpBuiltin, len(c.chunk.shapes)-1, 0)
		return nil
	}
	index, ok := c.functions[e.Callee]
	switch {
	case !ok:
		return errorf(e.Pos, "there is no function called %s", e.Callee)
	case len(e.Named) > 0:
		return errorf(e.Pos, "%s takes no named arguments", e.Callee)
	case len(e.Args) != c.chunk.Functions[index].Params:
		return errorf(e.Pos, "%s takes %d arguments, not %d", e.Callee, c.chunk.Functions[index].Params, len(e.Args))
	}
	c.emit(e.Pos, OpCall, index, len(e.Args))
	return nil
}

func (c *compiler) all(exprs ...Expr) error {
	for _, e := range exprs {
		if err := c.expression(e); err != nil {
			return err
		}
	}
	return nil
}
