package r8_test

import (
	"testing"

	r8 "github.com/bitfield/go-machine"
)

func TestNewCPU_InitialisesCPU(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	if cpu.PC != 0 {
		t.Errorf("after New, want PC == 0, got %d", cpu.PC)
	}
	if cpu.A != 0 {
		t.Errorf("after New, want A == 0, got %d", cpu.A)
	}
	if cpu.B != 0 {
		t.Errorf("after New, want B == 0, got %d", cpu.B)
	}
	if cpu.Zero {
		t.Errorf("after New, want zero == false, got true")
	}
	if cpu.Carry {
		t.Errorf("after New, want carry == false, got true")
	}
	got := cpu.Mem[0]
	if got != 0 {
		t.Errorf("after New, want Mem[0] == 0, got %d", got)
	}
}

func TestStepIncrementsPC(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.Step()
	if cpu.PC != 1 {
		t.Errorf("want PC == 1, got %d", cpu.PC)
	}
	cpu.Step()
	if cpu.PC != 2 {
		t.Errorf("want PC == 2, got %d", cpu.PC)
	}
}

func TestIncIncrementsRegister(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpINC_A,
		r8.OpINC_B,
		r8.OpHALT,
	})
	cpu.B = 1
	cpu.Zero = true
	cpu.Run()
	if cpu.A != 1 {
		t.Errorf("want A == 1, got %d", cpu.A)
	}
	if cpu.B != 2 {
		t.Errorf("want B == 2, got %d", cpu.B)
	}
	if cpu.Zero {
		t.Errorf("want zero == false, got true")
	}
}

func TestIncWrapsAFrom255To0(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.A = 255
	cpu.LoadProgram([]byte{
		r8.OpINC_A,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 0 {
		t.Errorf("want A == 0, got %d", cpu.A)
	}
	if !cpu.Zero {
		t.Errorf("want zero == true, got false")
	}
}

func TestDecDecrementsRegister(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.A = 1
	cpu.LoadProgram([]byte{
		r8.OpDEC_A,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 0 {
		t.Errorf("want A == 0, got %d", cpu.A)
	}
	if !cpu.Zero {
		t.Errorf("want zero == true, got false")
	}
	cpu.Zero = false
	cpu.B = 1
	cpu.LoadProgram([]byte{
		r8.OpDEC_B,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Zero {
		t.Errorf("want zero == true, got false")
	}
}

func TestDecWrapsAFrom0To255(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpDEC_A,
		r8.OpHALT,
	})
	cpu.A = 0
	cpu.Zero = true
	cpu.Run()
	if cpu.A != 255 {
		t.Errorf("want A == 255, got %d", cpu.A)
	}
	if cpu.Zero {
		t.Errorf("want zero == false, got true")
	}
}

func TestStepWrapsPCFrom65535To0(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.PC = 65535
	cpu.Step()
	if cpu.PC != 0 {
		t.Errorf("want PC == 0, got %d", cpu.PC)
	}
}

func TestMemoryIsBytes(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	var value byte = 0
	cpu.Mem[0] = value
}

func TestRunRunsUntilHalted(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpINC_A,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 1 {
		t.Errorf("want A == 1, got %d", cpu.A)
	}
	if cpu.PC != 258 {
		t.Errorf("want PC == 258, got %d", cpu.PC)
	}
}

func TestLdLoadsRegister(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 5,
		r8.OpLD_B, 6,
		r8.OpHALT,
	})
	cpu.A = 10
	cpu.Zero = true
	cpu.Run()
	if cpu.A != 5 {
		t.Errorf("want A == 5, got %d", cpu.A)
	}
	if cpu.B != 6 {
		t.Errorf("want B == 6, got %d", cpu.A)
	}
	if cpu.PC != 261 {
		t.Errorf("want PC == 261, got %d", cpu.PC)
	}
	if cpu.Zero {
		t.Errorf("want zero == false, got true")
	}
}

func TestLdSetsZeroFlag(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Zero {
		t.Errorf("want zero == true, got false")
	}
	cpu.Zero = false
	cpu.LoadProgram([]byte{
		r8.OpLD_B, 0,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Zero {
		t.Errorf("want zero == true, got false")
	}
}

func TestLdR1R2_LoadsRegisterFromRegister(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0xFF,
		r8.OpLD_R1R2, 0x01, // ld b, a
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.B != 0xFF {
		t.Errorf("want B == 0xFF, got 0x%02X", cpu.B)
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_B, 0x00,
		r8.OpLD_A, 0x01, // Z=0
		r8.OpLD_R1R2, 0x10, // ld a, b
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 0x00 {
		t.Errorf("want A == 0x00, got 0x%02X", cpu.A)
	}
	if !cpu.Zero {
		t.Error("zero not set")
	}
}

func TestStoreRegister_StoresRegisterToAddress(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x88,
		r8.OpLD_NN_A, 0xFF, 0xBF, // ld 0xBFFF, a
		r8.OpLD_B, 0x42,
		r8.OpLD_NN_B, 0xFE, 0xBF, // ld 0xBFFE, b
		r8.OpHALT,
	})
	cpu.Run()
	assertMem(t, cpu, 0xBFFF, 0x88)
	assertMem(t, cpu, 0xBFFE, 0x42)
}

func TestAddAddsToRegister(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpADD_A, 2,
		r8.OpADD_B, 2,
		r8.OpHALT,
	})
	cpu.A = 1
	cpu.Zero = true
	cpu.Run()
	if cpu.A != 3 {
		t.Errorf("want A == 3, got %d", cpu.A)
	}
	if cpu.B != 2 {
		t.Errorf("want B == 2, got %d", cpu.B)
	}
	if cpu.PC != 261 {
		t.Errorf("want PC == 261, got %d", cpu.PC)
	}
	if cpu.Zero {
		t.Errorf("want zero == false, got true")
	}
	if cpu.Carry {
		t.Errorf("want carry == false, got true")
	}
}

func TestAddSetsZeroAndCarryFlags(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.A = 1
	cpu.LoadProgram([]byte{
		r8.OpADD_A, 255,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Zero {
		t.Errorf("want zero == true, got false")
	}
	if !cpu.Carry {
		t.Errorf("want carry == true, got false")
	}
}

func TestAddIncludesCarry(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x00,
		r8.OpADD_A, 0x01,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 1 {
		t.Errorf("want A == 1, got %d", cpu.A)
	}
	if cpu.Carry {
		t.Errorf("want carry == false, got true")
	}
	cpu.PC = 0x0100
	cpu.Carry = true
	cpu.Run()
	if cpu.A != 2 {
		t.Errorf("want A == 2, got %d", cpu.A)
	}
	if cpu.Carry {
		t.Errorf("want carry == false, got true")
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0xFF,
		r8.OpCLC,
		r8.OpADD_A, 0x01,
		r8.OpHALT,
	})
	cpu.Carry = false
	cpu.Run()
	if cpu.A != 0 {
		t.Errorf("want A == 0, got %d", cpu.A)
	}
	if !cpu.Carry {
		t.Errorf("want carry == true, got false")
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0xFF,
		r8.OpADD_A, 0x00,
		r8.OpHALT,
	})
	cpu.Carry = true
	cpu.Run()
	if cpu.A != 0 {
		t.Errorf("want A == 0, got %d", cpu.A)
	}
	if !cpu.Carry {
		t.Errorf("want carry == true, got false")
	}
}

func TestSubSubtractsFromRegister(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x05,
		r8.OpSEC,
		r8.OpSUB_A, 0x01,
		r8.OpLD_B, 0x01,
		r8.OpSEC,
		r8.OpSUB_B, 0x05,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 0x04 {
		t.Errorf("want A == 0x04, got 0x%02X", cpu.A)
	}
	if cpu.B != 0xFC {
		t.Errorf("want B == 0xFC, got 0x%02X", cpu.B)
	}
	if cpu.Carry {
		t.Errorf("want carry == false, got true")
	}
}

func TestSubUpdatesZeroAndCarryFlags(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x01,
		r8.OpSEC,
		r8.OpSUB_A, 0x01,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Zero {
		t.Errorf("zero not set")
	}
	if !cpu.Carry {
		t.Errorf("want carry == true, got false")
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_B, 0x00,
		r8.OpSEC,
		r8.OpSUB_B, 0x01,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.Zero {
		t.Errorf("zero not cleared")
	}
	if cpu.Carry {
		t.Errorf("want carry == false, got true")
	}
}

func TestSubIncludesBorrow(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x05,
		r8.OpCLC,
		r8.OpSUB_A, 0x01,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 0x03 {
		t.Errorf("want A == 0x03, got 0x%02X", cpu.A)
	}
	if !cpu.Carry {
		t.Errorf("want carry == true, got false")
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_B, 0x00,
		r8.OpCLC,
		r8.OpSUB_B, 0x01,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.B != 0xFE {
		t.Errorf("want B == 0xFE, got 0x%02X", cpu.B)
	}
	if cpu.Carry {
		t.Errorf("want carry == false, got true")
	}
}

func TestJmpJumpsToSpecifiedAddress(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpJMP, 4, 0,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 5 {
		t.Errorf("want PC == 5, got %d", cpu.PC)
	}
}

func TestCallPushesPCAndJumpsToAddress(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpCALL, 0x04, 0x01,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.SP = 0x01FF
	cpu.Run()
	if cpu.PC != 0x0105 {
		t.Errorf("want PC == 0x0105, got 0x%04X", cpu.PC)
	}
	assertMem(t, cpu, 0x01FF, 0x01)
	assertMem(t, cpu, 0x01FE, 0x03)
	if cpu.SP != 0x01FD {
		t.Errorf("want SP == 0x01FD, got 0x%04X", cpu.SP)
	}
}

func TestRetJumpsToAddressFromStack(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpRET,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Mem[0x01FF] = 0x01
	cpu.Mem[0x01FE] = 0x02
	cpu.SP = 0x01FD
	cpu.Run()
	if cpu.PC != 0x0103 {
		t.Errorf("want PC == 0x0103, got 0x%04X", cpu.PC)
	}
	if cpu.SP != 0x01FF {
		t.Errorf("want SP == 0x01FF, got 0x%04X", cpu.SP)
	}
}

func TestBraAlwaysBranches(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpBRA, 1,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 260 {
		t.Errorf("want PC == 260, got %d", cpu.PC)
	}
}

func TestBranchesAllowNegativeDisplacement(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpBRA, 0x01,
		r8.OpHALT,
		r8.OpBRA, 0xFD,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 0x0103 {
		t.Errorf("want PC == 0x0103, got 0x%04X", cpu.PC)
	}
}

func TestBeqTakesBranchIfZeroFlagSet(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0,
		r8.OpBEQ, 1,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 262 {
		t.Errorf("want PC == 262, got %d", cpu.PC)
	}
}

func TestBeqDoesNotBranchIfZeroFlagClear(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 1,
		r8.OpBEQ, 1,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 261 {
		t.Errorf("want PC == 261, got %d", cpu.PC)
	}
}

func TestBneTakesBranchIfZeroFlagClear(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x01,
		r8.OpBNE, 0x01,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 0x0106 {
		t.Errorf("want PC == 0x0106, got 0x%04X", cpu.PC)
	}
}

func TestBneDoesNotBranchIfZeroFlagSet(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x00,
		r8.OpBNE, 0x01,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 0x0105 {
		t.Errorf("want PC == 0x0105, got 0x%04X", cpu.PC)
	}
}

func TestBcsTakesBranchIfCarryFlagSet(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpSEC,
		r8.OpBCS, 0x01,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 0x0105 {
		t.Errorf("want PC == 0x0105, got 0x%04X", cpu.PC)
	}
}

func TestBcsDoesNotBranchIfCarryFlagClear(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpCLC,
		r8.OpBCS, 0x01,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 0x0104 {
		t.Errorf("want PC == 0x0104, got 0x%04X", cpu.PC)
	}
}

func TestBccTakesBranchIfCarryFlagClear(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpCLC,
		r8.OpBCC, 0x01,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 0x0105 {
		t.Errorf("want PC == 0x0105, got 0x%04X", cpu.PC)
	}
}

func TestBccDoesNotBranchIfCarryFlagSet(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpSEC,
		r8.OpBCC, 0x01,
		r8.OpHALT,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.PC != 0x0104 {
		t.Errorf("want PC == 0x0104, got 0x%04X", cpu.PC)
	}
}

func TestCmpUpdatesZeroFlag(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 1,
		r8.OpCMP_A, 1,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Zero {
		t.Errorf("want zero == true, got false")
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0,
		r8.OpCMP_A, 1,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.Zero {
		t.Errorf("want zero == false, got true")
	}
}

func TestCmpUpdatesCarryFlag(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 1,
		r8.OpCMP_A, 0,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Carry {
		t.Errorf("want carry == true, got false")
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 1,
		r8.OpCMP_A, 1,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Carry {
		t.Errorf("want carry == true, got false")
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0,
		r8.OpCMP_A, 1,
		r8.OpHALT,
	})
	cpu.Carry = true
	cpu.Run()
	if cpu.Carry {
		t.Errorf("want carry == false, got true")
	}
}

func TestSetRegister_SetsGivenRegisterToGivenValue(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.SetRegister(r8.RegA, 1)
	if cpu.A != 1 {
		t.Errorf("want A == 1, got %d", cpu.A)
	}
	cpu.SetRegister(r8.RegB, 2)
	if cpu.B != 2 {
		t.Errorf("want B == 2, got %d", cpu.A)
	}
}

func TestGetRegister_ReturnsGivenRegisterValue(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.A = 1
	gotA := cpu.GetRegister(r8.RegA)
	if gotA != 1 {
		t.Errorf("want A == 1, got %d", gotA)
	}
	cpu.B = 2
	gotB := cpu.GetRegister(r8.RegB)
	if gotB != 2 {
		t.Errorf("want B == 2, got %d", gotB)
	}
}

func TestTargetReturnsTargetRegisterForOpcode(t *testing.T) {
	t.Parallel()
	target := r8.Target(r8.OpADD_A)
	if target != r8.RegA {
		t.Errorf("want target %d, got %d", r8.RegA, target)
	}
	target = r8.Target(r8.OpADD_B)
	if target != r8.RegB {
		t.Errorf("want target %d, got %d", r8.RegB, target)
	}
}

func TestSecSetsCarry(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpSEC,
		r8.OpHALT,
	})
	cpu.Run()
	if !cpu.Carry {
		t.Errorf("carry not set")
	}
}

func TestClcClearsCarry(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpCLC,
		r8.OpHALT,
	})
	cpu.Carry = true
	cpu.Run()
	if cpu.Carry {
		t.Errorf("carry not cleared")
	}
}

func TestAndMasksRegister(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0xF4,
		r8.OpAND_A, 0x0F,
		r8.OpLD_B, 0xC1,
		r8.OpCMP_B, 0xC1, // Z=1
		r8.OpAND_B, 0x8F,
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 0x04 {
		t.Errorf("want A == 0x04, got 0x%02X", cpu.A)
	}
	if cpu.B != 0x81 {
		t.Errorf("want B == 0x81, got 0x%02X", cpu.B)
	}
	if cpu.Zero {
		t.Errorf("zero not cleared")
	}
}

func TestLsrShiftsRegister(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0xFF,
		r8.OpLSR, 0x10, // lsr a, 0x01
		r8.OpLD_B, 0x80,
		r8.OpLSR, 0x21, // lsr b, 0x02
		r8.OpHALT,
	})
	cpu.Zero = true
	cpu.Run()
	if cpu.A != 0x7F {
		t.Errorf("want A == 0x7F, got 0x%02X", cpu.A)
	}
	if cpu.B != 0x20 {
		t.Errorf("want B == 0x20, got 0x%02X", cpu.B)
	}
	if cpu.Zero {
		t.Errorf("zero not cleared")
	}
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x02,
		r8.OpLSR, 0x00, // lsr a, 0x00
		r8.OpLD_B, 0x80,
		r8.OpLSR, 0xF1, // lsr b, 0x0F
		r8.OpHALT,
	})
	cpu.Run()
	if cpu.A != 0x01 {
		t.Errorf("want A == 0x01, got 0x%02X", cpu.A)
	}
	if cpu.B != 0x00 {
		t.Errorf("want B == 0x00, got 0x%02X", cpu.B)
	}
	if !cpu.Zero {
		t.Errorf("zero not set")
	}
}

func TestPushStoresRegisterToAddressInSPAndDecrementsSP(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpLD_A, 0x42,
		r8.OpPUSH_A,
		r8.OpLD_B, 0x99,
		r8.OpPUSH_B,
		r8.OpHALT,
	})
	cpu.SP = 0x01FF
	cpu.Run()
	assertMem(t, cpu, 0x01FF, 0x42)
	assertMem(t, cpu, 0x01FE, 0x99)
	if cpu.SP != 0x01FD {
		t.Errorf("want SP == 0x01FD, got 0x%04X", cpu.SP)
	}
}

func TestPushPS_StoresFlagStateOnStack(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpPUSH_PS,           // Z=0, C=0
		r8.OpSEC, r8.OpPUSH_PS, // Z=0, C=1
		r8.OpLD_A, 0x00, r8.OpPUSH_PS, // Z=1, C=1
		r8.OpCLC, r8.OpPUSH_PS, // Z=1, C=0
		r8.OpHALT,
	})
	cpu.SP = 0x01FF
	cpu.Run()
	assertMem(t, cpu, 0x01FF, 0x00)
	assertMem(t, cpu, 0x01FE, 0x01)
	assertMem(t, cpu, 0x01FD, 0x03)
	assertMem(t, cpu, 0x01FC, 0x02)
	if cpu.SP != 0x01FB {
		t.Errorf("want SP == 0x01FB, got 0x%04X", cpu.SP)
	}
}

func TestPopIncrementsSPAndLoadsRegisterFromAddressInSP(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpPOP_A,
		r8.OpPOP_B,
		r8.OpHALT,
	})
	cpu.Mem[0x01FF] = 0x42
	cpu.Mem[0x01FE] = 0x99
	cpu.SP = 0x01FD
	cpu.Run()
	if cpu.A != 0x99 {
		t.Errorf("want A == 0x99, got 0x%02X", cpu.A)
	}
	if cpu.B != 0x42 {
		t.Errorf("want B == 0x42, got 0x%02X", cpu.B)
	}
	if cpu.SP != 0x01FF {
		t.Errorf("want SP == 0x01FF, got 0x%04X", cpu.SP)
	}
}

func TestPopPS_RestoresFlagStateFromStack(t *testing.T) {
	t.Parallel()
	cpu := r8.NewCPU()
	cpu.LoadProgram([]byte{
		r8.OpPOP_PS,
		r8.OpPOP_PS,
		r8.OpPOP_PS,
		r8.OpPOP_PS,
	})
	cpu.SP = 0x01FB
	cpu.Mem[0x01FF] = 0x00
	cpu.Mem[0x01FE] = 0x01
	cpu.Mem[0x01FD] = 0x02
	cpu.Mem[0x01FC] = 0x03
	cpu.Step() // PS=0x03
	if !cpu.Zero {
		t.Errorf("zero not set")
	}
	if !cpu.Carry {
		t.Errorf("carry not set")
	}
	cpu.Step() // PS=0x02
	if !cpu.Zero {
		t.Errorf("zero not set")
	}
	if cpu.Carry {
		t.Errorf("carry not cleared")
	}
	cpu.Step() // PS=0x01
	if cpu.Zero {
		t.Errorf("zero not cleared")
	}
	if !cpu.Carry {
		t.Errorf("carry not set")
	}
	cpu.Step() // PS=0x00
	if cpu.Zero {
		t.Errorf("zero not cleared")
	}
	if cpu.Carry {
		t.Errorf("carry not cleared")
	}
	if cpu.SP != 0x01FF {
		t.Errorf("want SP == 0x01FF, got 0x%04X", cpu.SP)
	}
}

func assertMem(t *testing.T, cpu *r8.CPU, addr uint16, value byte) {
	t.Helper()
	if cpu.Mem[addr] != value {
		t.Errorf("want Mem[0x%04X] == 0x%02X, got 0x%02X", addr, value, cpu.Mem[addr])
	}
}
