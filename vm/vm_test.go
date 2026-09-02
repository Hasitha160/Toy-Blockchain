package vm

import (
	"testing"
)

// 1. ගණිතමය ක්‍රියාකාරකම් සහ State Store කිරීම පරීක්ෂාව
func TestVMExecutionAndStateStore(t *testing.T) {
	vm := NewVM()

	// Smart Contract Code: (10 + 20) ගණනය කර 'balance' නමින් save කිරීම
	script := []string{
		"PUSH 10",
		"PUSH 20",
		"ADD",
		"STORE balance",
	}

	err := vm.Execute(script)
	if err != nil {
		t.Fatalf("VM Execution failed: %v", err)
	}

	expectedBalance := 30
	if vm.State["balance"] != expectedBalance {
		t.Errorf("Expected balance %d, got %d", expectedBalance, vm.State["balance"])
	}
}

// 2. EQUAL කොන්දේසි පරීක්ෂාව (Conditional Logic)
func TestVMConditionalLogic(t *testing.T) {
	vm := NewVM()

	// Smart Contract Code: 50 සහ 50 සමානදැයි බලා 'is_unlocked' ලෙස save කිරීම
	script := []string{
		"PUSH 50",
		"PUSH 50",
		"EQUAL",
		"STORE is_unlocked",
	}

	err := vm.Execute(script)
	if err != nil {
		t.Fatalf("VM Execution failed: %v", err)
	}

	if vm.State["is_unlocked"] != 1 {
		t.Errorf("Expected is_unlocked to be 1 (true), got %d", vm.State["is_unlocked"])
	}
}

// 3. Stack Underflow Error පරීක්ෂාව
func TestVMStackUnderflow(t *testing.T) {
	vm := NewVM()

	// අගයන් නොමැතිව ADD කිරීමට උත්සාහ කිරීම
	script := []string{
		"ADD",
	}

	err := vm.Execute(script)
	if err == nil {
		t.Errorf("Expected stack underflow error, but executed successfully")
	}
}