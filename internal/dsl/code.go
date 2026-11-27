package dsl

import (
	"fmt"
	"strings"
)

// Bytecode is a flat list of simple instructions for an imaginary machine with
// a stack. "2 + 3 * 4" becomes
//
//	const 2, const 3, const 4, binary *, binary +
//
// Operands are pushed, and each operator replaces its inputs with its result.
// Control flow, which the tree showed by nesting, becomes jumps.

// Op is an operation.
type Op uint8

// The operations. A and B are an instruction's operands.
const (
	OpConst      Op = iota // push constants[A]
	OpNothing              // push nothing
	OpLoad                 // push local slot A
	OpStore                // pop into local slot A
	OpLoadGlobal           // push global slot A, from inside a function
	OpPop                  // discard the top
	OpList                 // pop A values into a list
	OpIndex                // pop an index and a list, push the item
	OpUnary                // replace the top using operator Kind(A)
	OpBinary               // pop two, push the result of operator Kind(A)
	OpBool                 // fail unless the top is a boolean
	OpJump                 // continue at A
	OpJumpIfNot            // pop a boolean; continue at A if false
	OpShortcut             // if the top is the boolean B==1, continue at A, keeping it
	OpIterCheck            // fail unless the top is a list
	OpNext                 // slots A=list, A+1=position: push the next item, or continue at B
	OpBuiltin              // call shapes[A]
	OpCall                 // call function A with B arguments
	OpReturn               // pop a value and return it to the caller
)

var opNames = [...]string{"const", "nothing", "load", "store", "gload", "pop", "list", "index", "unary", "binary",
	"bool", "jump", "jumpifnot", "shortcut", "itercheck", "next", "builtin", "call", "return"}

// Instruction is one step. It is a struct for readability. A real VM often packs
// instructions into bytes to keep more of the program in the processor's cache;
// try that in your port and measure.
type Instruction struct {
	Op   Op
	A, B int
	// Pos is kept so that errors at run time can name a line.
	Pos Pos
}

// Function is compiled code and what running it needs. The top level is
// function 0.
type Function struct {
	Name   string
	Params int
	Code   []Instruction
	// Slots is how many local variables there are, parameters first. Names is
	// what they were called, which only the disassembler needs.
	Slots int
	Names []string
}

// shape describes one call of a built-in: how many positional arguments, and
// the names of the others, in the order they are on the stack.
type shape struct {
	name       string
	positional int
	named      []string
}

// Chunk is a compiled program.
type Chunk struct {
	Functions []*Function
	Constants []Value
	shapes    []shape
	// End is the position to blame for what is wrong with the program overall.
	End Pos
}

// Disassemble renders a chunk for people. It is the first tool to reach for
// when a compiler produces something wrong.
func (c *Chunk) Disassemble() string {
	var b strings.Builder
	for _, f := range c.Functions {
		fmt.Fprintf(&b, "== %s\n", f.Name)
		for i, in := range f.Code {
			fmt.Fprintf(&b, "%04d  line %-4d %-9s", i, in.Pos.Line, opNames[in.Op])
			switch in.Op {
			case OpConst:
				fmt.Fprintf(&b, " %#v", c.Constants[in.A])
			case OpLoad, OpStore:
				fmt.Fprintf(&b, " %d (%s)", in.A, f.Names[in.A])
			case OpLoadGlobal:
				fmt.Fprintf(&b, " %d (%s)", in.A, c.Functions[0].Names[in.A])
			case OpList, OpJump, OpJumpIfNot, OpShortcut:
				fmt.Fprintf(&b, " %d", in.A)
			case OpUnary, OpBinary:
				fmt.Fprintf(&b, " %s", Kind(in.A))
			case OpNext:
				fmt.Fprintf(&b, " %d else %d", in.A, in.B)
			case OpBuiltin:
				s := c.shapes[in.A]
				fmt.Fprintf(&b, " %s/%d", s.name, s.positional)
				for _, n := range s.named {
					fmt.Fprintf(&b, " %s:", n)
				}
			case OpCall:
				fmt.Fprintf(&b, " %s/%d", c.Functions[in.A].Name, in.B)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}
