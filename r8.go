// Package r8 emulates a simple CPU called the R8.
package r8

const (
	// Opcodes
	OpDEC_A = 64
	OpHALT  = 0
	OpINC_A = 48
	OpLD_A  = 16
)

// CPU represents the CPU's state.
type CPU struct {
	A   byte
	Mem [65536]byte
	PC  uint16
}

// NewCPU returns an initialised [CPU], ready to use.
func NewCPU() *CPU {
	return &CPU{}
}

// Run runs the CPU until halted.
func (cpu *CPU) Run() {
	for cpu.Step() {
	}
}

// Step fetches and executes the next instruction from memory.
//
// It returns `false` if that instruction was `halt`, or `true` otherwise.
func (cpu *CPU) Step() bool {
	opcode := cpu.Mem[cpu.PC]
	cpu.PC++
	switch opcode {
	case OpDEC_A:
		cpu.A--
	case OpHALT:
		return false
	case OpINC_A:
		cpu.A++
	case OpLD_A:
		operand := cpu.Mem[cpu.PC]
		cpu.PC++
		cpu.A = operand
	}
	return true
}
