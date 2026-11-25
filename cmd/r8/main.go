package main

import (
	"fmt"

	r8 "github.com/bitfield/go-machine"
)

func main() {
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 65,
		r8.OpLD_B, 10,
		r8.OpTRAP, 32,
		r8.OpDEC_B,
		r8.OpBEQ, 3,
		r8.OpJMP, 4, 0,
		r8.OpHALT,
	})
	fmt.Println("  PC  A  B Z NEXT")
	var cmd string
	for {
		fmt.Printf("%04d %02d %02d %d  %3d >", cpu.PC, cpu.A, cpu.B, bit(cpu.Zero), cpu.Mem[cpu.PC])
		fmt.Scanln(&cmd)
		if cmd == "g" {
			cpu.Run()
		} else {
			cpu.Step()
		}
	}
}

func bit(value bool) uint8 {
	if value {
		return 1
	}
	return 0
}
