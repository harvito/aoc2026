package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type button struct {
	kind string
	a    int64
	b    int64
}

func parseButton(token string) (button, error) {
	value := strings.Trim(token, "[]")
	switch {
	case value == "oct", value == "bksp":
		return button{kind: value}, nil
	case strings.HasPrefix(value, "*"), strings.HasPrefix(value, "/"):
		n, err := strconv.ParseInt(value[1:], 10, 64)
		if err != nil {
			return button{}, fmt.Errorf("invalid button %q: %w", token, err)
		}
		if value[0] == '/' && n == 0 {
			return button{}, fmt.Errorf("invalid button %q: division by zero", token)
		}
		return button{kind: value[:1], a: n}, nil
	case strings.Contains(value, "->"):
		parts := strings.Split(value, "->")
		if len(parts) != 2 || len(parts[0]) != 1 || len(parts[1]) != 1 {
			return button{}, fmt.Errorf("invalid replacement button %q", token)
		}
		a, errA := strconv.ParseInt(parts[0], 10, 64)
		b, errB := strconv.ParseInt(parts[1], 10, 64)
		if errA != nil || errB != nil {
			return button{}, fmt.Errorf("invalid replacement button %q", token)
		}
		return button{kind: "replace", a: a, b: b}, nil
	default:
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || len(value) != 1 {
			return button{}, fmt.Errorf("invalid append button %q", token)
		}
		return button{kind: "append", a: n}, nil
	}
}

func (b button) press(value int64) int64 {
	switch b.kind {
	case "append":
		if value == 0 {
			return b.a
		}
		return value*10 + b.a
	case "*":
		return value * b.a
	case "/":
		return value / b.a
	case "replace":
		digits := strconv.FormatInt(value, 10)
		digits = strings.ReplaceAll(digits, strconv.FormatInt(b.a, 10), strconv.FormatInt(b.b, 10))
		result, _ := strconv.ParseInt(digits, 10, 64)
		return result
	case "oct":
		result, _ := strconv.ParseInt(strconv.FormatInt(value, 8), 10, 64)
		return result
	case "bksp":
		return value / 10
	default:
		panic("unknown button kind")
	}
}

func reachableSum(buttons []button) int64 {
	reachable := map[int64]struct{}{0: {}}
	frontier := []int64{0}
	for presses := 0; presses < 3; presses++ {
		next := make([]int64, 0)
		for _, value := range frontier {
			for _, b := range buttons {
				result := b.press(value)
				if _, exists := reachable[result]; !exists {
					reachable[result] = struct{}{}
					next = append(next, result)
				}
			}
		}
		frontier = next
	}

	var sum int64
	for value := range reachable {
		sum += value
	}
	return sum
}

func reachableAllSum(buttons []button) int64 {
	reachable := map[int64]struct{}{0: {}}
	frontier := []int64{0}
	for len(frontier) > 0 {
		next := make([]int64, 0)
		for _, value := range frontier {
			for _, b := range buttons {
				result := b.press(value)
				if result > 9999 {
					result = value
				}
				if _, exists := reachable[result]; !exists {
					reachable[result] = struct{}{}
					next = append(next, result)
				}
			}
		}
		frontier = next
	}

	var sum int64
	for value := range reachable {
		sum += value
	}
	return sum
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt:", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	buttons := make([]button, 0)
	for scanner.Scan() {
		for _, token := range strings.Fields(scanner.Text()) {
			b, err := parseButton(token)
			if err != nil {
				fmt.Println("Error parsing input:", err)
				os.Exit(1)
			}
			buttons = append(buttons, b)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input.txt:", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", reachableSum(buttons))
	fmt.Println("Part 2:", reachableAllSum(buttons))
}
