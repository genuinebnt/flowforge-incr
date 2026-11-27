package dsl

import (
	"slices"

	"flowforge/internal/workflow"
)

// The virtual machine: one loop that reads an instruction and does it.
//
// A call does not recurse in Go. It pushes a frame (which function, where in
// it, its variables), and returning pops one. So the program's depth is data
// the machine can count and limit.
//
// It trusts the compiler: the stack always holds what an instruction needs, and
// every slot is stored before it is loaded.

type frame struct {
	fn    *Function
	pc    int
	slots []Value
}

type machine struct {
	stack   []Value
	frames  []*frame
	builder builder
}

func (m *machine) push(v Value) { m.stack = append(m.stack, v) }

func (m *machine) pop() Value {
	v := m.stack[len(m.stack)-1]
	m.stack = m.stack[:len(m.stack)-1]
	return v
}

func (m *machine) top() Value { return m.stack[len(m.stack)-1] }

// popN removes the top n values and returns them in the order they were pushed.
// It copies, because the stack's memory is reused.
func (m *machine) popN(n int) []Value {
	values := slices.Clone(m.stack[len(m.stack)-n:])
	m.stack = m.stack[:len(m.stack)-n]
	return values
}

func run(chunk *Chunk) (workflow.Definition, error) {
	main := chunk.Functions[0]
	globals := &frame{fn: main, slots: make([]Value, main.Slots)}
	m := &machine{frames: []*frame{globals}}
	for {
		f := m.frames[len(m.frames)-1]
		if f.pc >= len(f.fn.Code) {
			// Only the top level runs off its end; functions always return.
			return m.builder.definition(chunk.End)
		}
		in := f.fn.Code[f.pc]
		f.pc++
		if err := m.step(chunk, globals, f, in); err != nil {
			return workflow.Definition{}, err
		}
	}
}

func (m *machine) step(chunk *Chunk, globals, f *frame, in Instruction) error {
	var result Value
	var err error
	switch in.Op {
	case OpConst:
		result = chunk.Constants[in.A]
	case OpNothing:
		result = nil
	case OpLoad:
		result = f.slots[in.A]
	case OpLoadGlobal:
		result = globals.slots[in.A]
	case OpStore:
		f.slots[in.A] = m.pop()
		return nil
	case OpPop:
		m.pop()
		return nil
	case OpList:
		result, err = m.builder.list(in.Pos, m.popN(in.A))
	case OpIndex:
		at := m.pop()
		result, err = m.builder.index(in.Pos, m.pop(), at)
	case OpUnary:
		result, err = unary(in.Pos, Kind(in.A), m.pop())
	case OpBinary:
		right := m.pop()
		result, err = m.builder.binary(in.Pos, Kind(in.A), m.pop(), right)
	case OpBool:
		_, err = condition(in.Pos, m.top())
		return err
	case OpJump:
		f.pc = in.A
		return nil
	case OpJumpIfNot:
		ok, err := condition(in.Pos, m.pop())
		if err == nil && !ok {
			f.pc = in.A
		}
		return err
	case OpShortcut:
		if m.top() == (in.B == 1) {
			f.pc = in.A
		}
		return nil
	case OpIterCheck:
		_, err = iterable(in.Pos, m.top())
		return err
	case OpNext:
		items, position := f.slots[in.A].([]Value), f.slots[in.A+1].(int64)
		if position >= int64(len(items)) {
			f.pc = in.B
			return nil
		}
		f.slots[in.A+1] = position + 1
		result, err = items[position], m.builder.charge(in.Pos, 1)
	case OpBuiltin:
		s := chunk.shapes[in.A]
		values := m.popN(len(s.named))
		var named []namedValue
		for i, name := range s.named {
			named = append(named, namedValue{name, values[i]})
		}
		result, err = m.builder.call(in.Pos, s.name, m.popN(s.positional), named)
	case OpCall:
		if len(m.frames) > maxCallDepth {
			return errorf(in.Pos, "functions call each other too deeply")
		}
		if err := m.builder.charge(in.Pos, 1); err != nil {
			return err
		}
		callee := chunk.Functions[in.A]
		next := &frame{fn: callee, slots: make([]Value, callee.Slots)}
		copy(next.slots, m.popN(in.B)) // the parameters are the first slots
		m.frames = append(m.frames, next)
		return nil
	case OpReturn:
		// The value is already on top, where the caller expects it.
		m.frames = m.frames[:len(m.frames)-1]
		return nil
	default:
		return errorf(in.Pos, "internal: unknown instruction %d", in.Op)
	}
	if err != nil {
		return err
	}
	m.push(result)
	return nil
}
