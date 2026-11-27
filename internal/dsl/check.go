package dsl

import "slices"

// The type checker walks the tree before anything runs and works out the type
// of every expression.
//
// # What it promises
//
// A program it accepts never fails at run time because a value has the wrong
// type. That is soundness. It does NOT promise the program succeeds: division
// by zero, an index out of range, a negative retry count and the fuel limit
// depend on values, which it does not know.
//
// The price is that some programs which would have run are rejected, such as a
// wrong type in a branch that is never taken.
//
// # How: bidirectional checking
//
// Two functions call each other:
//
//	infer(e)        what type does e have?
//	check(e, want)  does e have type want?
//
// Most types flow upwards, from the leaves (infer). Some expressions cannot say
// their own type: [] could be a list of anything. There the surroundings must
// supply it (check): a declared variable, a parameter, a return type. That is
// why annotations are required on functions and almost nowhere else.
//
// Hindley-Milner inference would need fewer annotations, with unification. This
// is far smaller, and its errors point at the expression that is wrong.
type checker struct {
	scope     *typeScope
	globals   *typeScope
	functions map[string]*FnStmt
	// current is the function being checked, or nil at the top level.
	current *FnStmt
	results map[*FnStmt]Type
	params  map[*FnStmt][]Type
}

type typeScope struct {
	variables map[string]Type
	outer     *typeScope
}

func (s *typeScope) lookup(name string) (Type, bool) {
	for ; s != nil; s = s.outer {
		if t, ok := s.variables[name]; ok {
			return t, true
		}
	}
	return Type{}, false
}

// Check reports the first type or name error in a program.
func Check(program *Program) error {
	globals := &typeScope{variables: map[string]Type{}}
	c := &checker{scope: globals, globals: globals, functions: map[string]*FnStmt{},
		results: map[*FnStmt]Type{}, params: map[*FnStmt][]Type{}}
	for _, stmt := range program.Stmts {
		if err := c.statement(stmt); err != nil {
			return err
		}
	}
	return nil
}

// resolve turns a written type into a Type.
func resolve(t *TypeExpr) (Type, error) {
	if t.Name == "list" {
		if t.Elem == nil {
			return Type{}, errorf(t.Pos, "say what the list holds, as in list[task]")
		}
		elem, err := resolve(t.Elem)
		return listOf(elem), err
	}
	named, ok := namedTypes[t.Name]
	if !ok || t.Elem != nil {
		return Type{}, errorf(t.Pos, "there is no type called %s (there are int, duration, bool, string, task and list[...])", t.Name)
	}
	return named, nil
}

// These rules mirror the compiler's, so that a name error is the same wherever
// it is found.
func (c *checker) taken(name string) bool {
	_, local := c.scope.lookup(name)
	_, global := c.globals.lookup(name)
	_, function := c.functions[name]
	return local || global || function || slices.Contains(builtinNames, name)
}

func (c *checker) declare(pos Pos, name string, t Type) error {
	if c.taken(name) {
		return errorf(pos, "%s is already defined", name)
	}
	c.scope.variables[name] = t
	return nil
}

func (c *checker) variable(pos Pos, name string) (Type, error) {
	if t, ok := c.scope.lookup(name); ok {
		return t, nil
	}
	if t, ok := c.globals.lookup(name); ok {
		return t, nil
	}
	return Type{}, errorf(pos, "%s is not defined", name)
}

func (c *checker) block(stmts []Stmt) error {
	c.scope = &typeScope{map[string]Type{}, c.scope}
	defer func() { c.scope = c.scope.outer }()
	for _, stmt := range stmts {
		if err := c.statement(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (c *checker) condition(e Expr) error {
	t, err := c.infer(e)
	if err == nil && !t.Equal(tBool) {
		err = errorf(e.Position(), "a condition must be a boolean, not %s", t.describe())
	}
	return err
}

func (c *checker) statement(stmt Stmt) error {
	switch s := stmt.(type) {
	case *LetStmt:
		var t Type
		var err error
		if s.Type != nil {
			if t, err = resolve(s.Type); err == nil {
				err = c.check(s.Value, t)
			}
		} else {
			t, err = c.value(s.Value)
		}
		if err != nil {
			return err
		}
		return c.declare(s.Pos, s.Name, t)
	case *AssignStmt:
		t, local := c.scope.lookup(s.Name)
		if !local {
			if _, global := c.globals.lookup(s.Name); global {
				return errorf(s.Pos, "a function cannot change the outer variable %s", s.Name)
			}
			return errorf(s.Pos, "%s is not defined", s.Name)
		}
		// A variable keeps its type for life.
		return c.check(s.Value, t)
	case *ExprStmt:
		_, err := c.infer(s.Expr)
		return err
	case *IfStmt:
		if err := c.condition(s.Cond); err != nil {
			return err
		}
		if err := c.block(s.Then); err != nil {
			return err
		}
		return c.block(s.Else)
	case *ForStmt:
		t, err := c.infer(s.List)
		if err != nil {
			return err
		}
		if t.kind != kindList {
			return errorf(s.Pos, "for needs a list, not %s", t.describe())
		}
		c.scope = &typeScope{map[string]Type{}, c.scope}
		defer func() { c.scope = c.scope.outer }()
		if err := c.declare(s.Pos, s.Var, *t.elem); err != nil {
			return err
		}
		return c.block(s.Body)
	case *FnStmt:
		return c.function(s)
	case *ReturnStmt:
		if c.current == nil {
			return errorf(s.Pos, "return is only allowed inside a function")
		}
		result := c.results[c.current]
		switch {
		case s.Value == nil && !result.Equal(tNothing):
			return errorf(s.Pos, "%s must return %s", c.current.Name, result.describe())
		case s.Value != nil && result.Equal(tNothing):
			return errorf(s.Pos, "%s declares no result, so it cannot return a value (add -> type)", c.current.Name)
		case s.Value != nil:
			return c.check(s.Value, result)
		}
		return nil
	}
	return errorf(stmt.Position(), "internal: unknown statement")
}

func (c *checker) function(s *FnStmt) error {
	if c.taken(s.Name) {
		return errorf(s.Pos, "%s is already defined", s.Name)
	}
	result := tNothing
	var err error
	if s.Result != nil {
		if result, err = resolve(s.Result); err != nil {
			return err
		}
	}
	var params []Type
	for _, p := range s.Params {
		if p.Type == nil {
			return errorf(p.Pos, "give %s a type, as in %s: string", p.Name, p.Name)
		}
		t, err := resolve(p.Type)
		if err != nil {
			return err
		}
		params = append(params, t)
	}
	// The signature is recorded before the body is checked. A recursive call is
	// then checked against what is declared, with no need to look inside.
	c.functions[s.Name], c.results[s], c.params[s] = s, result, params

	outerScope, outerFn := c.scope, c.current
	c.scope, c.current = &typeScope{variables: map[string]Type{}}, s
	defer func() { c.scope, c.current = outerScope, outerFn }()
	for i, p := range s.Params {
		if err := c.declare(p.Pos, p.Name, params[i]); err != nil {
			return err
		}
	}
	if err := c.block(s.Body); err != nil {
		return err
	}
	if !result.Equal(tNothing) && !alwaysReturns(s.Body) {
		return errorf(s.Pos, "%s can reach its end without returning %s", s.Name, result.describe())
	}
	return nil
}

// alwaysReturns reports whether every path through the statements returns.
//
// It is deliberately simple. A loop never counts, since its list may be empty,
// and a condition is not evaluated, even if it is the constant true. Being too
// strict is safe; being too lenient would break soundness.
func alwaysReturns(stmts []Stmt) bool {
	return slices.ContainsFunc(stmts, func(stmt Stmt) bool {
		switch s := stmt.(type) {
		case *ReturnStmt:
			return true
		case *IfStmt:
			return alwaysReturns(s.Then) && alwaysReturns(s.Else)
		}
		return false
	})
}

// value infers an expression that must produce something.
func (c *checker) value(e Expr) (Type, error) {
	t, err := c.infer(e)
	if err == nil && t.Equal(tNothing) {
		err = errorf(e.Position(), "this produces no value")
	}
	return t, err
}

// check verifies that e has type want. Where e cannot say its own type, want
// supplies it.
func (c *checker) check(e Expr, want Type) error {
	if list, ok := e.(*ListLit); ok && want.kind == kindList {
		for _, item := range list.Items {
			if err := c.check(item, *want.elem); err != nil {
				return err
			}
		}
		return nil
	}
	got, err := c.infer(e)
	if err == nil && !got.Equal(want) {
		err = errorf(e.Position(), "expected %s, found %s", want.describe(), got.describe())
	}
	return err
}

func (c *checker) infer(expr Expr) (Type, error) {
	switch e := expr.(type) {
	case *IntLit:
		return tInt, nil
	case *DurationLit:
		return tDuration, nil
	case *StringLit:
		return tString, nil
	case *BoolLit:
		return tBool, nil
	case *Name:
		return c.variable(e.Pos, e.Name)
	case *ListLit:
		if len(e.Items) == 0 {
			return Type{}, errorf(e.Pos, "cannot tell what this empty list holds; declare it, as in: let x: list[task] = []")
		}
		elem, err := c.value(e.Items[0])
		if err != nil {
			return Type{}, err
		}
		for _, item := range e.Items[1:] {
			if err := c.check(item, elem); err != nil {
				return Type{}, err
			}
		}
		return listOf(elem), nil
	case *Unary:
		t, err := c.infer(e.Operand)
		if err != nil {
			return Type{}, err
		}
		if (e.Op == Not && t.Equal(tBool)) || (e.Op == Minus && t.Equal(tInt)) {
			return t, nil
		}
		return Type{}, errorf(e.Pos, "cannot apply %s to %s", e.Op, t.describe())
	case *Index:
		list, err := c.infer(e.List)
		if err != nil {
			return Type{}, err
		}
		at, err := c.infer(e.At)
		if err != nil {
			return Type{}, err
		}
		if list.kind != kindList || !at.Equal(tInt) {
			return Type{}, errorf(e.Pos, "cannot index %s with %s", list.describe(), at.describe())
		}
		return *list.elem, nil
	case *Binary:
		return c.binary(e)
	case *Call:
		return c.call(e)
	}
	return Type{}, errorf(expr.Position(), "internal: unknown expression")
}

// operator is one allowed combination. The table below IS the typing rule for
// operators; it must agree with what value.go does at run time.
type operator struct {
	op          Kind
	left, right typeKind
}

var operators = func() map[operator]Type {
	rules := map[operator]Type{
		{Plus, kindString, kindString}:      tString,
		{Plus, kindDuration, kindDuration}:  tDuration,
		{Minus, kindDuration, kindDuration}: tDuration,
		{Star, kindDuration, kindInt}:       tDuration,
		{Star, kindInt, kindDuration}:       tDuration,
		{Slash, kindDuration, kindInt}:      tDuration,
	}
	for _, op := range []Kind{Plus, Minus, Star, Slash, Percent} {
		rules[operator{op, kindInt, kindInt}] = tInt
	}
	for _, op := range []Kind{Lt, Le, Gt, Ge} {
		for _, k := range []typeKind{kindInt, kindDuration, kindString} {
			rules[operator{op, k, k}] = tBool
		}
	}
	return rules
}()

func (c *checker) binary(e *Binary) (Type, error) {
	if e.Op == And || e.Op == Or {
		for _, side := range []Expr{e.Left, e.Right} {
			if err := c.condition(side); err != nil {
				return Type{}, err
			}
		}
		return tBool, nil
	}
	left, err := c.value(e.Left)
	if err != nil {
		return Type{}, err
	}
	if e.Op == Eq || e.Op == Ne {
		right, err := c.value(e.Right)
		if err == nil && !left.Equal(right) {
			err = errorf(e.Pos, "cannot compare %s with %s", left.describe(), right.describe())
		}
		return tBool, err
	}
	right, err := c.value(e.Right)
	if err != nil {
		return Type{}, err
	}
	if result, ok := operators[operator{e.Op, left.kind, right.kind}]; ok {
		return result, nil
	}
	return Type{}, errorf(e.Pos, "cannot apply %s to %s and %s", e.Op, left.describe(), right.describe())
}

func (c *checker) call(e *Call) (Type, error) {
	if slices.Contains(builtinNames, e.Callee) {
		return c.builtin(e)
	}
	fn, ok := c.functions[e.Callee]
	switch {
	case !ok:
		return Type{}, errorf(e.Pos, "there is no function called %s", e.Callee)
	case len(e.Named) > 0:
		return Type{}, errorf(e.Pos, "%s takes no named arguments", e.Callee)
	case len(e.Args) != len(fn.Params):
		return Type{}, errorf(e.Pos, "%s takes %d arguments, not %d", fn.Name, len(fn.Params), len(e.Args))
	}
	for i, arg := range e.Args {
		if err := c.check(arg, c.params[fn][i]); err != nil {
			return Type{}, err
		}
	}
	return c.results[fn], nil
}

// builtin checks the built-ins by hand. Several accept more than one type, which
// functions written in the language cannot do.
func (c *checker) builtin(e *Call) (Type, error) {
	fail := func(format string, args ...any) (Type, error) { return Type{}, errorf(e.Pos, format, args...) }
	if e.Callee == "task" {
		return c.taskCall(e)
	}
	if len(e.Named) > 0 {
		return fail("%s takes no named arguments", e.Callee)
	}
	oneOf := func(arg Expr, message string, allowed ...typeKind) error {
		t, err := c.infer(arg)
		if err == nil && !slices.Contains(allowed, t.kind) {
			err = errorf(e.Pos, "%s", message)
		}
		return err
	}
	switch e.Callee {
	case "workflow":
		if len(e.Args) != 1 {
			return fail(`workflow takes one string: workflow("name")`)
		}
		return tNothing, c.check(e.Args[0], tString)
	case "len":
		if len(e.Args) != 1 {
			return fail("len takes a list or a string")
		}
		return tInt, oneOf(e.Args[0], "len takes a list or a string", kindList, kindString)
	case "str":
		if len(e.Args) != 1 {
			return fail("str takes one value")
		}
		return tString, oneOf(e.Args[0], "str takes a number, duration, boolean, string or task",
			kindInt, kindDuration, kindBool, kindString, kindTask)
	case "range":
		if len(e.Args) < 1 || len(e.Args) > 2 {
			return fail("range takes range(end) or range(start, end)")
		}
		for _, arg := range e.Args {
			if err := c.check(arg, tInt); err != nil {
				return Type{}, err
			}
		}
		return listOf(tInt), nil
	case "append":
		if len(e.Args) != 2 {
			return fail("append takes a list and an item")
		}
		// The result is a list of what the first list holds. If that is [], the
		// item has to say.
		if list, ok := e.Args[0].(*ListLit); ok && len(list.Items) == 0 {
			item, err := c.value(e.Args[1])
			return listOf(item), err
		}
		list, err := c.infer(e.Args[0])
		if err != nil {
			return Type{}, err
		}
		if list.kind != kindList {
			return fail("append takes a list and an item")
		}
		return list, c.check(e.Args[1], *list.elem)
	}
	return fail("there is no function called %s", e.Callee)
}

var namedTaskArgs = map[string]Type{
	"retries": tInt, "weight": tInt, "fail": tInt, "backoff": tDuration, "timeout": tDuration,
}

func (c *checker) taskCall(e *Call) (Type, error) {
	if len(e.Args) < 2 || len(e.Args) > 3 {
		return Type{}, errorf(e.Pos, "task takes an id, a duration and optionally a list of dependencies")
	}
	if err := c.check(e.Args[0], tString); err != nil {
		return Type{}, err
	}
	// A bare number is no longer a duration: say 400ms.
	if err := c.check(e.Args[1], tDuration); err != nil {
		return Type{}, err
	}
	if len(e.Args) == 3 {
		if err := c.dependencies(e.Args[2]); err != nil {
			return Type{}, err
		}
	}
	for _, n := range e.Named {
		if n.Name == "after" {
			if len(e.Args) == 3 {
				return Type{}, errorf(n.Pos, "give the dependencies once, either third or as after:")
			}
			if err := c.dependencies(n.Value); err != nil {
				return Type{}, err
			}
			continue
		}
		want, ok := namedTaskArgs[n.Name]
		if !ok {
			return Type{}, errorf(n.Pos, "task has no argument called %s", n.Name)
		}
		if err := c.check(n.Value, want); err != nil {
			return Type{}, err
		}
	}
	return tTask, nil
}

// dependencies accepts a list of tasks or of ids. Written out literally, a list
// may mix the two, and may be empty.
func (c *checker) dependencies(e Expr) error {
	isDependency := func(t Type) bool { return t.Equal(tTask) || t.Equal(tString) }
	if list, ok := e.(*ListLit); ok {
		for _, item := range list.Items {
			t, err := c.infer(item)
			if err != nil {
				return err
			}
			if !isDependency(t) {
				return errorf(item.Position(), "a dependency must be a task or its id, not %s", t.describe())
			}
		}
		return nil
	}
	t, err := c.infer(e)
	if err != nil {
		return err
	}
	if t.kind != kindList {
		return errorf(e.Position(), "dependencies must be a list, not %s", t.describe())
	}
	if !isDependency(*t.elem) {
		return errorf(e.Position(), "a dependency must be a task or its id, not %s", t.elem.describe())
	}
	return nil
}
