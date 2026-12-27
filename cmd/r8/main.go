package main

import (
	"fmt"
	"os"

	r8 "github.com/bitfield/go-machine"
)

const USAGE = "Usage: r8 FILE"

func main() {
	if len(os.Args) < 2 {
		fmt.Println(USAGE)
		return
	}
	program, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cpu := r8.NewCPU()
	cpu.SP = 0xBFFF
	cpu.LoadProgram(program)
	fmt.Println("  PC  A  B   SP ZC NEXT")
	var cmd string
	for {
		fmt.Printf("%04X %02X %02X %04X %d%d   %02X >", cpu.PC, cpu.A, cpu.B, cpu.SP, r8.Bit(cpu.Zero), r8.Bit(cpu.Carry), cpu.Mem[cpu.PC])
		fmt.Scanln(&cmd)
		if cmd == "g" {
			cpu.Run()
		} else {
			cpu.Step()
		}
	}
}
