// Package dsl is a small language for describing workflows.
//
//	source --lexer--> tokens --parser--> tree --checker--> compiler --> VM --> workflow
//
// The language is statically typed.
//
// A program only DESCRIBES a workflow. Running it produces an ordinary
// workflow.Definition, which is then validated exactly like a JSON one. It has
// no access to files, the network or the clock.
package dsl

import "fmt"

// Pos is a place in the source, counting from 1. Columns count characters.
type Pos struct{ Line, Col int }

// Error is a problem in a program. Every stage reports where.
type Error struct {
	Pos Pos
	Msg string
	// fault marks a run-time failure that the type checker exists to prevent.
	// Reaching one in a checked program means the checker is wrong, and the
	// soundness tests look for exactly that.
	fault bool
}

func (e *Error) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.Pos.Line, e.Pos.Col, e.Msg)
}

func errorf(pos Pos, format string, args ...any) *Error {
	return &Error{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

func faultf(pos Pos, format string, args ...any) *Error {
	e := errorf(pos, format, args...)
	e.fault = true
	return e
}

// Kind is the sort of a token.
//
// Port note: a Rust enum with data would let a token carry its value, instead
// of the shared Text field here.
type Kind int

// The token kinds.
const (
	EOF Kind = iota
	Newline
	Ident
	Int
	String
	Duration
	Let // keywords
	Fn
	Return
	If
	Else
	For
	In
	True
	False
	LBrace
	RBrace
	Colon
	Eq
	Ne
	Lt
	Le
	Gt
	Ge
	And
	Or
	Not
	Percent
	Arrow
	LParen
	RParen
	LBracket
	RBracket
	Comma
	Assign
	Plus
	Minus
	Star
	Slash
)

var kindNames = map[Kind]string{
	EOF: "end of file", Newline: "end of line", Ident: "a name", Int: "a number", String: "a string",
	Let: "let", LParen: "(", RParen: ")", LBracket: "[", RBracket: "]", Comma: ",", Assign: "=",
	Plus: "+", Minus: "-", Star: "*", Slash: "/", Percent: "%",
	Duration: "a duration", Fn: "fn", Return: "return", If: "if", Else: "else", For: "for", In: "in",
	True: "true", False: "false", LBrace: "{", RBrace: "}", Colon: ":",
	Arrow: "->", Eq: "==", Ne: "!=", Lt: "<", Le: "<=", Gt: ">", Ge: ">=", And: "&&", Or: "||", Not: "!",
}

func (k Kind) String() string { return kindNames[k] }

var keywords = map[string]Kind{
	"let": Let, "fn": Fn, "return": Return, "if": If, "else": Else, "for": For, "in": In,
	"true": True, "false": False,
}

// Token is one word of the program.
type Token struct {
	Kind Kind
	// Text is the name or number as written, or a string's decoded value. A
	// duration's is the number, with its unit in Unit.
	Text string
	Unit string
	Pos  Pos
}
