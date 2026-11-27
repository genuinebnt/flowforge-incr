package dsl

// The syntax tree. Each node remembers where it came from, for error messages.
//
// Port note: Go models "one of several node types" with interfaces and type
// switches, and nothing checks that a switch is complete. In Rust these are
// enums, matched exhaustively. Consider storing nodes in an arena and referring
// to them by index; look at how oxc_allocator approaches that.

// Expr is something that produces a value.
type Expr interface{ Position() Pos }

// Stmt is something that is carried out.
type Stmt interface{ Position() Pos }

type node struct{ Pos Pos }

// Position implements Expr and Stmt.
func (n node) Position() Pos { return n.Pos }

// The expressions.
type (
	IntLit struct {
		node
		Value int64
	}
	DurationLit struct {
		node
		Value Millis
	}
	StringLit struct {
		node
		Value string
	}
	BoolLit struct {
		node
		Value bool
	}
	ListLit struct {
		node
		Items []Expr
	}
	Name struct {
		node
		Name string
	}
	// Binary covers every two-sided operator, && and || included, although
	// those two may not evaluate their right side.
	Binary struct {
		node
		Op          Kind
		Left, Right Expr
	}
	Unary struct {
		node
		Op      Kind // Minus or Not
		Operand Expr
	}
	Index struct {
		node
		List, At Expr
	}
	Call struct {
		node
		Callee string
		Args   []Expr
		// Named arguments follow the positional ones, as in after: [a].
		Named []NamedArg
	}
)

// NamedArg is one "name: value" argument.
type NamedArg struct {
	Name  string
	Value Expr
	Pos   Pos
}

// The statements.
type (
	LetStmt struct {
		node
		Name  string
		Type  *TypeExpr // nil if the value decides
		Value Expr
	}
	AssignStmt struct {
		node
		Name  string
		Value Expr
	}
	ExprStmt struct {
		node
		Expr Expr
	}
	IfStmt struct {
		node
		Cond       Expr
		Then, Else []Stmt // "else if" is an Else holding one IfStmt
	}
	ForStmt struct {
		node
		Var  string
		List Expr
		Body []Stmt
	}
	FnStmt struct {
		node
		Name   string
		Params []Param
		Result *TypeExpr // nil for no result
		Body   []Stmt
	}
	ReturnStmt struct {
		node
		Value Expr // nil for a bare return
	}
)

// Param is one parameter of a function.
type Param struct {
	Name string
	Type *TypeExpr
	Pos  Pos
}

// TypeExpr is a type as written: a name, with an element type for list[...].
type TypeExpr struct {
	Name string
	Elem *TypeExpr
	Pos  Pos
}

// Program is a parsed source file.
type Program struct{ Stmts []Stmt }
