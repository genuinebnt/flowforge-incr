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
// The tree's shape has turned into the order of the instructions, so running it
// needs no recursion and no looking back at the tree.

// Op is an operation.
type Op uint8

// The operations. A is the instruction's operand.
const (
	OpConst  Op = iota // push constants[A]
	OpLoad             // push the variable in slot A
	OpStore            // pop into slot A
	OpPop              // discard the top
	OpList             // pop A values into a list
	OpBinary           // pop two, push the result of operator Kind(A)
	OpNegate           // negate the top
	OpCall             // pop B arguments, call builtins[A], push its result
)

var opNames = [...]string{"const", "load", "store", "pop", "list", "binary", "negate", "call"}

// Instruction is one step. It is a struct for readability. A real VM often packs
// instructions into bytes to keep more of the program in the processor's cache;
// try that in your port and measure.
type Instruction struct {
	Op   Op
	A, B int
	// Pos is kept so that errors at run time can name a line.
	Pos Pos
}

// Chunk is a compiled program.
type Chunk struct {
	Code      []Instruction
	Constants []Value
	// Slots is how many variables there are, and Names what they were called,
	// which only the disassembler needs.
	Slots int
	Names []string
	// End is the position to blame for what is wrong with the program overall.
	End Pos
}

var builtinNames = []string{"workflow", "task"}

// Disassemble renders a chunk for people. It is the first tool to reach for
// when a compiler produces something wrong.
func (c *Chunk) Disassemble() string {
	var b strings.Builder
	for i, in := range c.Code {
		fmt.Fprintf(&b, "%04d  line %-4d %-7s", i, in.Pos.Line, opNames[in.Op])
		switch in.Op {
		case OpConst:
			fmt.Fprintf(&b, " %#v", c.Constants[in.A])
		case OpLoad, OpStore:
			fmt.Fprintf(&b, " %d (%s)", in.A, c.Names[in.A])
		case OpList:
			fmt.Fprintf(&b, " %d", in.A)
		case OpBinary:
			fmt.Fprintf(&b, " %s", Kind(in.A))
		case OpCall:
			fmt.Fprintf(&b, " %s/%d", builtinNames[in.A], in.B)
		}
		b.WriteByte('\n')
	}
	return b.String()
}
