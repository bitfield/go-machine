package main

import (
	"fmt"

	r8 "github.com/bitfield/go-machine"
)

func main() {
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 10,
		r8.OpDEC_A,
		r8.OpBEQ, 3,
		r8.OpJMP, 2, 0,
		r8.OpHALT,
	})
	fmt.Println("  PC  A Z NEXT")
	for {
		fmt.Printf("%04d %02d %d  %3d >", cpu.PC, cpu.A, bit(cpu.Zero), cpu.Mem[cpu.PC])
		fmt.Scanln()
		cpu.Step()
	}
}

func bit(value bool) uint8 {
	if value {
		return 1
	}
	return 0
}
