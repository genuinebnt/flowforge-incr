package dsl

import (
	"slices"

	"flowforge/internal/workflow"
)

// The virtual machine: one loop that reads an instruction and does it.
//
// It trusts the compiler: the stack always holds what an instruction needs, and
// every slot is stored before it is loaded. Those invariants are why the
// compiler is careful to leave one value per expression and none per statement.
type machine struct {
	stack   []Value
	slots   []Value
	builder builder
}

func (m *machine) push(v Value) { m.stack = append(m.stack, v) }

func (m *machine) pop() Value {
	v := m.stack[len(m.stack)-1]
	m.stack = m.stack[:len(m.stack)-1]
	return v
}

// popN removes the top n values and returns them in the order they were pushed.
// It copies, because the stack's memory is reused.
func (m *machine) popN(n int) []Value {
	values := slices.Clone(m.stack[len(m.stack)-n:])
	m.stack = m.stack[:len(m.stack)-n]
	return values
}

func run(chunk *Chunk) (workflow.Definition, error) {
	m := &machine{slots: make([]Value, chunk.Slots)}
	for pc := 0; pc < len(chunk.Code); pc++ {
		in := chunk.Code[pc]
		var result Value
		var err error
		switch in.Op {
		case OpConst:
			result = chunk.Constants[in.A]
		case OpLoad:
			result = m.slots[in.A]
		case OpStore:
			m.slots[in.A] = m.pop()
			continue
		case OpPop:
			m.pop()
			continue
		case OpList:
			result = m.popN(in.A)
		case OpBinary:
			right := m.pop()
			result, err = arithmetic(in.Pos, Kind(in.A), m.pop(), right)
		case OpNegate:
			result, err = negate(in.Pos, m.pop())
		case OpCall:
			result, err = m.builder.call(in.Pos, builtinNames[in.A], m.popN(in.B))
		default:
			err = errorf(in.Pos, "internal: unknown instruction %d", in.Op)
		}
		if err != nil {
			return workflow.Definition{}, err
		}
		m.push(result)
	}
	return m.builder.definition(chunk.End)
}
