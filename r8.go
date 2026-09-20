// Package r8 emulates a simple CPU called the R8.
package r8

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

// Step fetches and executes the next instruction from memory.
func (cpu *CPU) Step() {
	opcode := cpu.Mem[cpu.PC]
	cpu.PC++
	switch opcode {
	case 48: // `inc a`
		cpu.A++
	case 64: // `dec a`
		cpu.A--
	}
}
