package dsl

import (
	"slices"

	"flowforge/internal/workflow"
)

// This interpreter no longer runs programs. It remains as the reference: it is
// simple enough to trust, so tests compare the compiler and VM against it.
//
// A tree-walking interpreter evaluates a node by evaluating its children and
// combining the results. The tree is the program.

// scope is the variables visible in one block, linked to the enclosing one.
type scope struct {
	variables map[string]Value
	outer     *scope
	// inFunction marks scopes belonging to a function call. Assignments may not
	// reach out of them.
	inFunction bool
	// visible, on a function's outermost scope, holds what had been declared
	// above the function. Nothing else beyond this scope can be seen.
	visible *declarations
}

// declarations are the top-level names that exist at one point in the source.
type declarations struct{ variables, functions map[string]bool }

func newScope(outer *scope) *scope {
	return &scope{variables: map[string]Value{}, outer: outer, inFunction: outer != nil && outer.inFunction}
}

func (s *scope) lookup(name string) *scope {
	for ; s != nil; s = s.outer {
		if _, ok := s.variables[name]; ok {
			return s
		}
		// Leaving a function: only names that stood above it may be found. This
		// is lexical scoping. Without it a function would also see whatever
		// happened to exist by the time it was CALLED.
		if s.visible != nil && !s.visible.variables[name] {
			return nil
		}
	}
	return nil
}

// function returns the function that code in s may call by this name.
func (in *interpreter) function(s *scope, name string) *FnStmt {
	for ; s != nil; s = s.outer {
		if s.visible != nil && !s.visible.functions[name] {
			return nil
		}
	}
	return in.functions[name]
}

type interpreter struct {
	globals   *scope
	functions map[string]*FnStmt
	above     map[string]*declarations // for each function
	depth     int
	builder   builder
}

// returning carries a return value up through the enclosing statements.
type returning struct{ value Value }

func interpret(program *Program) (workflow.Definition, error) {
	in := &interpreter{globals: newScope(nil), functions: map[string]*FnStmt{}, above: map[string]*declarations{}}
	end := Pos{1, 1}
	for _, stmt := range program.Stmts {
		r, err := in.execute(in.globals, stmt)
		if err != nil {
			return workflow.Definition{}, err
		}
		if r != nil {
			return workflow.Definition{}, errorf(stmt.Position(), "return is only allowed inside a function")
		}
		end = stmt.Position()
	}
	return in.builder.definition(end)
}

func (in *interpreter) taken(s *scope, name string) bool {
	return s.lookup(name) != nil || in.function(s, name) != nil || slices.Contains(builtinNames, name)
}

func (in *interpreter) declare(s *scope, pos Pos, name string, v Value) error {
	if in.taken(s, name) {
		return errorf(pos, "%s is already defined", name)
	}
	s.variables[name] = v
	return nil
}

func (in *interpreter) block(outer *scope, stmts []Stmt) (*returning, error) {
	s := newScope(outer)
	for _, stmt := range stmts {
		if r, err := in.execute(s, stmt); r != nil || err != nil {
			return r, err
		}
	}
	return nil, nil
}

func (in *interpreter) execute(s *scope, stmt Stmt) (*returning, error) {
	switch st := stmt.(type) {
	case *LetStmt:
		v, err := in.eval(s, st.Value)
		if err != nil {
			return nil, err
		}
		return nil, in.declare(s, st.Pos, st.Name, v)
	case *AssignStmt:
		v, err := in.eval(s, st.Value)
		if err != nil {
			return nil, err
		}
		owner := s.lookup(st.Name)
		if owner == nil {
			return nil, errorf(st.Pos, "%s is not defined", st.Name)
		}
		if s.inFunction && !owner.inFunction {
			return nil, errorf(st.Pos, "a function cannot change the outer variable %s", st.Name)
		}
		owner.variables[st.Name] = v
		return nil, nil
	case *ExprStmt:
		_, err := in.eval(s, st.Expr)
		return nil, err
	case *IfStmt:
		v, err := in.eval(s, st.Cond)
		if err != nil {
			return nil, err
		}
		ok, err := condition(st.Cond.Position(), v)
		if err != nil {
			return nil, err
		}
		if ok {
			return in.block(s, st.Then)
		}
		return in.block(s, st.Else)
	case *ForStmt:
		v, err := in.eval(s, st.List)
		if err != nil {
			return nil, err
		}
		items, err := iterable(st.Pos, v)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if err := in.builder.charge(st.Pos, 1); err != nil {
				return nil, err
			}
			turn := newScope(s)
			if err := in.declare(turn, st.Pos, st.Var, item); err != nil {
				return nil, err
			}
			if r, err := in.block(turn, st.Body); r != nil || err != nil {
				return r, err
			}
		}
		return nil, nil
	case *FnStmt:
		if in.taken(s, st.Name) {
			return nil, errorf(st.Pos, "%s is already defined", st.Name)
		}
		in.functions[st.Name] = st
		above := &declarations{map[string]bool{}, map[string]bool{}}
		for name := range in.globals.variables {
			above.variables[name] = true
		}
		for name := range in.functions { // itself included, so it can recurse
			above.functions[name] = true
		}
		in.above[st.Name] = above
		return nil, nil
	case *ReturnStmt:
		if st.Value == nil {
			return &returning{}, nil
		}
		v, err := in.eval(s, st.Value)
		if err != nil {
			return nil, err
		}
		return &returning{v}, nil
	}
	return nil, errorf(stmt.Position(), "internal: unknown statement")
}

func (in *interpreter) eval(s *scope, expr Expr) (Value, error) {
	switch e := expr.(type) {
	case *IntLit:
		return e.Value, nil
	case *DurationLit:
		return e.Value, nil
	case *StringLit:
		return e.Value, nil
	case *BoolLit:
		return e.Value, nil
	case *Name:
		owner := s.lookup(e.Name)
		if owner == nil {
			return nil, errorf(e.Pos, "%s is not defined", e.Name)
		}
		return owner.variables[e.Name], nil
	case *ListLit:
		items, err := in.evalAll(s, e.Items)
		if err != nil {
			return nil, err
		}
		return in.builder.list(e.Pos, items)
	case *Unary:
		v, err := in.eval(s, e.Operand)
		if err != nil {
			return nil, err
		}
		return unary(e.Pos, e.Op, v)
	case *Index:
		both, err := in.evalAll(s, []Expr{e.List, e.At})
		if err != nil {
			return nil, err
		}
		return in.builder.index(e.Pos, both[0], both[1])
	case *Binary:
		left, err := in.eval(s, e.Left)
		if err != nil {
			return nil, err
		}
		if e.Op == And || e.Op == Or {
			l, err := condition(e.Pos, left)
			if err != nil {
				return nil, err
			}
			if l == (e.Op == Or) { // the left side has decided
				return l, nil
			}
			right, err := in.eval(s, e.Right)
			if err != nil {
				return nil, err
			}
			return condition(e.Pos, right)
		}
		right, err := in.eval(s, e.Right)
		if err != nil {
			return nil, err
		}
		return in.builder.binary(e.Pos, e.Op, left, right)
	case *Call:
		return in.call(s, e)
	}
	return nil, errorf(expr.Position(), "internal: unknown expression")
}

func (in *interpreter) call(s *scope, e *Call) (Value, error) {
	args, err := in.evalAll(s, e.Args)
	if err != nil {
		return nil, err
	}
	var named []namedValue
	for _, n := range e.Named {
		v, err := in.eval(s, n.Value)
		if err != nil {
			return nil, err
		}
		named = append(named, namedValue{n.Name, v})
	}
	if slices.Contains(builtinNames, e.Callee) {
		return in.builder.call(e.Pos, e.Callee, args, named)
	}
	fn := in.function(s, e.Callee)
	switch {
	case fn == nil:
		return nil, errorf(e.Pos, "there is no function called %s", e.Callee)
	case len(named) > 0:
		return nil, errorf(e.Pos, "%s takes no named arguments", e.Callee)
	case len(args) != len(fn.Params):
		return nil, errorf(e.Pos, "%s takes %d arguments, not %d", fn.Name, len(fn.Params), len(args))
	case in.depth >= maxCallDepth:
		return nil, errorf(e.Pos, "functions call each other too deeply")
	}
	if err := in.builder.charge(e.Pos, 1); err != nil {
		return nil, err
	}
	// A function sees the globals and its own variables, never the caller's.
	frame := &scope{variables: map[string]Value{}, outer: in.globals, inFunction: true, visible: in.above[fn.Name]}
	for i, param := range fn.Params {
		if err := in.declare(frame, param.Pos, param.Name, args[i]); err != nil {
			return nil, err
		}
	}
	in.depth++
	defer func() { in.depth-- }()
	r, err := in.block(frame, fn.Body)
	if err != nil || r == nil {
		return nil, err
	}
	return r.value, nil
}

// evalAll evaluates from left to right. The order matters, because calls
// declare tasks.
func (in *interpreter) evalAll(s *scope, exprs []Expr) ([]Value, error) {
	values := make([]Value, len(exprs))
	for i, e := range exprs {
		v, err := in.eval(s, e)
		if err != nil {
			return nil, err
		}
		values[i] = v
	}
	return values, nil
}
