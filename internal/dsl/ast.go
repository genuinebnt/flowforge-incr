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
	StringLit struct {
		node
		Value string
	}
	ListLit struct {
		node
		Items []Expr
	}
	Name struct {
		node
		Name string
	}
	Binary struct {
		node
		Op          Kind
		Left, Right Expr
	}
	Negate struct {
		node
		Operand Expr
	}
	Call struct {
		node
		Callee string
		Args   []Expr
	}
)

// The statements.
type (
	LetStmt struct {
		node
		Name  string
		Value Expr
	}
	ExprStmt struct {
		node
		Expr Expr
	}
)

// Program is a parsed source file.
type Program struct{ Stmts []Stmt }
