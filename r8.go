// Package r8 emulates a simple CPU called the R8.
package r8

import (
	"encoding/binary"
	"fmt"
)

const (
	// Opcodes
	OpADD_A   = 80
	OpADD_B   = 81
	OpAND_A   = 0x80
	OpAND_B   = 0x81
	OpBCC     = 0xF4
	OpBCS     = 0xF3
	OpBEQ     = 241
	OpBNE     = 0xF2
	OpBRA     = 240
	OpCALL    = 0xF8
	OpCLC     = 0x04
	OpCMP_A   = 112
	OpCMP_B   = 113
	OpDEC_A   = 64
	OpDEC_B   = 65
	OpHALT    = 0
	OpINC_A   = 48
	OpINC_B   = 49
	OpJMP     = 247
	OpLD_A    = 16
	OpLD_B    = 17
	OpLD_NN_A = 0x20
	OpLD_NN_B = 0x21
	OpLD_R1R2 = 0x1E
	OpLSR     = 0xC2
	OpPOP_A   = 0xE0
	OpPOP_B   = 0xE1
	OpPOP_PS  = 0xEC
	OpPUSH_A  = 0xD0
	OpPUSH_B  = 0xD1
	OpPUSH_PS = 0xDC
	OpRET     = 0x07
	OpSEC     = 0x03
	OpSUB_A   = 0x60
	OpSUB_B   = 0x61
	OpTRAP    = 249

	RegA = 0
	RegB = 1
)

// CPU represents the CPU's state.
type CPU struct {
	A, B  byte
	Carry bool
	Mem   [65536]byte
	PC    uint16
	SP    uint16
	Zero  bool
}

// NewCPU returns an initialised [CPU], ready to use.
func NewCPU() *CPU {
	return &CPU{}
}

// Branch adjusts PC by the given (signed) displacement.
func (cpu *CPU) Branch(displacement byte) {
	cpu.PC += uint16(int8(displacement))
}

// Fetch returns the value at PC, and increments PC.
func (cpu *CPU) Fetch() byte {
	value := cpu.Mem[cpu.PC]
	cpu.PC++
	return value
}

// Fetch16 returns the 16-bit value at PC, and double-increments PC.
func (cpu *CPU) Fetch16() uint16 {
	lo := cpu.Fetch()
	hi := cpu.Fetch()
	return binary.LittleEndian.Uint16([]byte{lo, hi})
}

// GetRegister returns the value in register `reg`.
func (cpu *CPU) GetRegister(reg byte) byte {
	switch reg {
	case RegA:
		return cpu.A
	case RegB:
		return cpu.B
	default:
		panic(fmt.Sprintf("invalid register ID %d", reg))
	}
}

// LoadProgram stores the given program in memory, and sets PC to its starting address.
func (cpu *CPU) LoadProgram(program []byte) {
	copy(cpu.Mem[256:], program)
	cpu.PC = 256
}

// Pop increments SP and returns the value in memory at SP.
func (cpu *CPU) Pop() byte {
	cpu.SP++
	return cpu.Mem[cpu.SP]
}

// Push stores the given value in memory at SP, and decrements SP.
func (cpu *CPU) Push(value byte) {
	cpu.Mem[cpu.SP] = value
	cpu.SP--
}

// Run runs the CPU until halted.
func (cpu *CPU) Run() {
	for cpu.Step() {
	}
}

// SetRegister sets register `reg` to the value `value`.
func (cpu *CPU) SetRegister(reg byte, value byte) {
	switch reg {
	case RegA:
		cpu.A = value
	case RegB:
		cpu.B = value
	default:
		panic(fmt.Sprintf("invalid register ID %d", reg))
	}
}

// Step fetches and executes the next instruction from memory.
//
// It returns `false` if that instruction was `halt`, or `true` otherwise.
func (cpu *CPU) Step() bool {
	opcode := cpu.Fetch()
	target := Target(opcode)
	switch opcode {
	case OpADD_A, OpADD_B:
		operand := cpu.Fetch()
		value := cpu.GetRegister(target)
		result16 := uint16(value) + uint16(operand) + uint16(Bit(cpu.Carry))
		value = byte(result16)
		cpu.SetRegister(target, value)
		cpu.UpdateZero(value)
		cpu.Carry = result16 > 255
	case OpAND_A, OpAND_B:
		operand := cpu.Fetch()
		value := cpu.GetRegister(target)
		value &= operand
		cpu.SetRegister(target, value)
		cpu.UpdateZero(value)
	case OpBCC:
		displacement := cpu.Fetch()
		if !cpu.Carry {
			cpu.Branch(displacement)
		}
	case OpBCS:
		displacement := cpu.Fetch()
		if cpu.Carry {
			cpu.Branch(displacement)
		}
	case OpBEQ:
		displacement := cpu.Fetch()
		if cpu.Zero {
			cpu.Branch(displacement)
		}
	case OpBNE:
		displacement := cpu.Fetch()
		if !cpu.Zero {
			cpu.Branch(displacement)
		}
	case OpBRA:
		displacement := cpu.Fetch()
		cpu.Branch(displacement)
	case OpCALL:
		addr := cpu.Fetch16()
		ret_hi := byte(cpu.PC >> 8)
		ret_lo := byte(cpu.PC)
		cpu.Push(ret_hi)
		cpu.Push(ret_lo)
		cpu.PC = addr
	case OpCLC:
		cpu.Carry = false
	case OpCMP_A, OpCMP_B:
		operand := cpu.Fetch()
		value := cpu.GetRegister(target)
		result16 := uint16(value) - uint16(operand)
		value = byte(result16)
		cpu.UpdateZero(value)
		cpu.Carry = result16 <= 255
	case OpDEC_A, OpDEC_B:
		value := cpu.GetRegister(target)
		value--
		cpu.SetRegister(target, value)
		cpu.UpdateZero(value)
	case OpHALT:
		return false
	case OpINC_A, OpINC_B:
		value := cpu.GetRegister(target)
		value++
		cpu.SetRegister(target, value)
		cpu.UpdateZero(cpu.B)
	case OpJMP:
		cpu.PC = cpu.Fetch16()
	case OpLD_A, OpLD_B:
		operand := cpu.Fetch()
		cpu.SetRegister(target, operand)
		cpu.UpdateZero(operand)
	case OpLD_NN_A, OpLD_NN_B:
		cpu.Mem[cpu.Fetch16()] = cpu.GetRegister(target)
	case OpLD_R1R2:
		operand := cpu.Fetch()
		target = Target(operand)
		value := cpu.GetRegister(operand >> 4)
		cpu.SetRegister(target, value)
		cpu.UpdateZero(value)
	case OpLSR:
		operand := cpu.Fetch()
		target = Target(operand)
		shift := max(1, operand>>4)
		value := cpu.GetRegister(target)
		value >>= shift
		cpu.SetRegister(target, value)
		cpu.UpdateZero(value)
	case OpPOP_A, OpPOP_B:
		cpu.SetRegister(target, cpu.Pop())
	case OpPOP_PS:
		value := cpu.Pop()
		cpu.Zero = value & 0x02 != 0
		cpu.Carry = value & 0x01 != 0
	case OpPUSH_A, OpPUSH_B:
		cpu.Push(cpu.GetRegister(target))
	case OpPUSH_PS:
		value := Bit(cpu.Zero)<<1 | Bit(cpu.Carry)
		cpu.Push(value)
	case OpRET:
		ret_lo := cpu.Pop()
		ret_hi := cpu.Pop()
		cpu.PC = binary.LittleEndian.Uint16([]byte{ret_lo, ret_hi})
	case OpSEC:
		cpu.Carry = true
	case OpSUB_A, OpSUB_B:
		operand := cpu.Fetch()
		value := cpu.GetRegister(target)
		result16 := uint16(value) - uint16(operand) - uint16(Bit(!cpu.Carry))
		value = byte(result16)
		cpu.SetRegister(target, value)
		cpu.UpdateZero(value)
		cpu.Carry = result16 <= 255
	case OpTRAP:
		operand := cpu.Fetch()
		if operand == 32 {
			fmt.Printf("%c", cpu.A)
		}
	}
	return true
}

// UpdateZero sets or clears the zero flag based on `value`.
func (cpu *CPU) UpdateZero(value byte) {
	cpu.Zero = value == 0
}

// Bit returns the byte value of `value`.
func Bit(value bool) uint8 {
	if value {
		return 1
	}
	return 0
}

// Target returns the register ID from the low nibble of `opcode`.
func Target(opcode byte) byte {
	return opcode & 0b0000_1111
}
