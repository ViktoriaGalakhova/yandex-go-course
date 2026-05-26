//go:build !solution

package main

import (
	"errors"
	"strconv"
	"strings"
)

type Evaluator struct {
	stack      []int
	dictionary map[string][]Action
}

type Action struct {
	IsItPush bool
	val      int
	act      string
}

func NewEvaluator() *Evaluator {
	eval := &Evaluator{
		stack:      []int{},
		dictionary: make(map[string][]Action),
	}

	words := []string{"+", "-", "*", "/", "dup", "drop", "swap", "over"}
	for _, name := range words {
		eval.dictionary[name] = []Action{{IsItPush: false, act: name}}
	}

	return eval
}

func (e *Evaluator) executeBuiltin(act string) error {
	switch act {
	case "+", "-", "*", "/", "swap", "over":
		if len(e.stack) < 2 {
			return errors.New("stack underflow")
		}
	case "dup", "drop":
		if len(e.stack) < 1 {
			return errors.New("stack underflow")
		}
	}

	switch act {
	case "+":
		a := e.stack[len(e.stack)-1]
		b := e.stack[len(e.stack)-2]
		e.stack = e.stack[:len(e.stack)-2]
		e.stack = append(e.stack, b+a)
	case "-":
		a := e.stack[len(e.stack)-1]
		b := e.stack[len(e.stack)-2]
		e.stack = e.stack[:len(e.stack)-2]
		e.stack = append(e.stack, b-a)
	case "*":
		a := e.stack[len(e.stack)-1]
		b := e.stack[len(e.stack)-2]
		e.stack = e.stack[:len(e.stack)-2]
		e.stack = append(e.stack, b*a)
	case "/":
		a := e.stack[len(e.stack)-1]
		b := e.stack[len(e.stack)-2]
		if a == 0 {
			return errors.New("zero")
		}
		e.stack = e.stack[:len(e.stack)-2]
		e.stack = append(e.stack, b/a)
	case "dup":
		a := e.stack[len(e.stack)-1]
		e.stack = append(e.stack, a)
	case "drop":
		e.stack = e.stack[:len(e.stack)-1]
	case "swap":
		a := e.stack[len(e.stack)-1]
		b := e.stack[len(e.stack)-2]
		e.stack[len(e.stack)-2] = a
		e.stack[len(e.stack)-1] = b
	case "over":
		a := e.stack[len(e.stack)-2]
		e.stack = append(e.stack, a)
	}

	return nil
}

func (e *Evaluator) Process(row string) ([]int, error) {
	args := strings.Fields(row)
	for i := 0; i < len(args); i++ {
		arg := strings.ToLower(args[i])

		if arg == ":" {
			if i+1 >= len(args) {
				return nil, errors.New("invalid format")
			}
			nameOfNewAct := strings.ToLower(args[i+1])
			if _, err := strconv.Atoi(nameOfNewAct); err == nil {
				return nil, errors.New("invalid format")
			}

			newacts := []Action{}
			j := i + 2
			end := false
			for j < len(args) {
				contain := strings.ToLower(args[j])
				if contain == ";" {
					end = true
					break
				}
				if n, err := strconv.Atoi(contain); err == nil {
					newacts = append(newacts, Action{IsItPush: true, val: n})
				} else if actions, ok := e.dictionary[contain]; ok {
					newacts = append(newacts, actions...)
				} else {
					return nil, errors.New("invalid format")
				}
				j++
			}
			if !end {
				return nil, errors.New("invalid format")
			}
			e.dictionary[nameOfNewAct] = newacts
			i = j
			continue
		}

		if n, err := strconv.Atoi(arg); err == nil {
			e.stack = append(e.stack, n)
			continue
		}

		if actions, ok := e.dictionary[arg]; ok {
			for _, act := range actions {
				if act.IsItPush {
					e.stack = append(e.stack, act.val)
				} else {
					if err := e.executeBuiltin(act.act); err != nil {
						return nil, err
					}
				}
			}
			continue
		}

		return nil, errors.New("invalid format")
	}

	res := make([]int, len(e.stack))
	copy(res, e.stack)
	return res, nil
}
