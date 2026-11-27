package dsl

import "flowforge/internal/workflow"

// This interpreter no longer runs programs. It remains as the reference: it is
// simple enough to trust, so tests compare the compiler and VM against it.
//
// A tree-walking interpreter: evaluating a node means evaluating its children
// and combining the results. The tree is the program.
//
// It is the simplest way to run a language, and each rule is visible in one
// place. It is not fast: every step chases pointers and switches on node types,
// and every variable is looked up by name. Step 50 compiles instead.
type interpreter struct {
	variables map[string]Value
	builder   builder
}

func interpret(program *Program) (workflow.Definition, error) {
	in := &interpreter{variables: map[string]Value{}}
	end := Pos{1, 1}
	for _, stmt := range program.Stmts {
		if err := in.execute(stmt); err != nil {
			return workflow.Definition{}, err
		}
		end = stmt.Position()
	}
	return in.builder.definition(end)
}

func (in *interpreter) execute(stmt Stmt) error {
	switch s := stmt.(type) {
	case *LetStmt:
		v, err := in.eval(s.Value)
		if err != nil {
			return err
		}
		if _, exists := in.variables[s.Name]; exists {
			return errorf(s.Pos, "%s is already defined", s.Name)
		}
		in.variables[s.Name] = v
		return nil
	case *ExprStmt:
		_, err := in.eval(s.Expr)
		return err
	}
	return errorf(stmt.Position(), "internal: unknown statement")
}

func (in *interpreter) eval(expr Expr) (Value, error) {
	switch e := expr.(type) {
	case *IntLit:
		return e.Value, nil
	case *StringLit:
		return e.Value, nil
	case *Name:
		v, ok := in.variables[e.Name]
		if !ok {
			return nil, errorf(e.Pos, "%s is not defined", e.Name)
		}
		return v, nil
	case *ListLit:
		items, err := in.evalAll(e.Items)
		return items, err
	case *Negate:
		v, err := in.eval(e.Operand)
		if err != nil {
			return nil, err
		}
		return negate(e.Pos, v)
	case *Binary:
		left, err := in.eval(e.Left)
		if err != nil {
			return nil, err
		}
		right, err := in.eval(e.Right)
		if err != nil {
			return nil, err
		}
		return arithmetic(e.Pos, e.Op, left, right)
	case *Call:
		args, err := in.evalAll(e.Args)
		if err != nil {
			return nil, err
		}
		return in.builder.call(e.Pos, e.Callee, args)
	}
	return nil, errorf(expr.Position(), "internal: unknown expression")
}

// evalAll evaluates from left to right. The order matters, because calls
// declare tasks.
func (in *interpreter) evalAll(exprs []Expr) ([]Value, error) {
	values := make([]Value, len(exprs))
	for i, e := range exprs {
		v, err := in.eval(e)
		if err != nil {
			return nil, err
		}
		values[i] = v
	}
	return values, nil
}
