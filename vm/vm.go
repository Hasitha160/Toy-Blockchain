package vm

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// VM State: Stack එක සහ Contract දත්ත ගබඩා වන Key-Value State එක
type VM struct {
	Stack []int
	State map[string]int
}

func NewVM() *VM {
	return &VM{
		Stack: []int{},
		State: make(map[string]int),
	}
}

// Stack operations
func (vm *VM) push(val int) {
	vm.Stack = append(vm.Stack, val)
}

func (vm *VM) pop() (int, error) {
	if len(vm.Stack) == 0 {
		return 0, errors.New("stack underflow: not enough elements on stack")
	}
	idx := len(vm.Stack) - 1
	val := vm.Stack[idx]
	vm.Stack = vm.Stack[:idx]
	return val, nil
}

// Execute: Smart Contract එකක උපදෙස් (Bytecode/Instructions) ක්‍රියාත්මක කිරීම
func (vm *VM) Execute(code []string) error {
	pc := 0 // Program Counter
	for pc < len(code) {
		instruction := strings.TrimSpace(code[pc])
		parts := strings.Split(instruction, " ")
		op := parts[0]

		switch op {
		case "PUSH":
			if len(parts) < 2 {
				return errors.New("PUSH requires a numeric operand")
			}
			val, err := strconv.Atoi(parts[1])
			if err != nil {
				return fmt.Errorf("invalid operand for PUSH: %v", err)
			}
			vm.push(val)

		case "ADD":
			b, err := vm.pop()
			if err != nil {
				return err
			}
			a, err := vm.pop()
			if err != nil {
				return err
			}
			vm.push(a + b)

		case "SUB":
			b, err := vm.pop()
			if err != nil {
				return err
			}
			a, err := vm.pop()
			if err != nil {
				return err
			}
			vm.push(a - b)

		case "EQUAL":
			b, err := vm.pop()
			if err != nil {
				return err
			}
			a, err := vm.pop()
			if err != nil {
				return err
			}
			if a == b {
				vm.push(1) // True
			} else {
				vm.push(0) // False
			}

		case "STORE":
			if len(parts) < 2 {
				return errors.New("STORE requires a variable name")
			}
			key := parts[1]
			val, err := vm.pop()
			if err != nil {
				return err
			}
			vm.State[key] = val

		case "LOAD":
			if len(parts) < 2 {
				return errors.New("LOAD requires a variable name")
			}
			key := parts[1]
			val, exists := vm.State[key]
			if !exists {
				return fmt.Errorf("variable '%s' not found in state", key)
			}
			vm.push(val)

		default:
			return fmt.Errorf("unknown opcode: %s", op)
		}
		pc++
	}
	return nil
}