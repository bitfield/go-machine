// Package r8 emulates a simple CPU called the R8.
package r8

// CPU represents the CPU's state.
type CPU struct {
	A   byte
	PC  uint16
	Mem [65536]byte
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
	case 0: // `halt`
		return false
	case 48: // `inc a`
		cpu.A++
	case 64: // `dec a`
		cpu.A--
	}
	return true
}
