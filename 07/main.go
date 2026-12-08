package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type point struct {
	x int
	y int
}

type instruction struct {
	target string
	kind   string
	a      string
	b      string
	dx     int
	dy     int
	point  point
}

func parsePoint(value string) (point, error) {
	parts := strings.Split(value, ",")
	if len(parts) != 2 {
		return point{}, fmt.Errorf("invalid coordinates %q", value)
	}
	x, err := strconv.Atoi(parts[0])
	if err != nil {
		return point{}, fmt.Errorf("invalid x coordinate %q", parts[0])
	}
	y, err := strconv.Atoi(parts[1])
	if err != nil {
		return point{}, fmt.Errorf("invalid y coordinate %q", parts[1])
	}
	return point{x: x, y: y}, nil
}

func parseInstruction(line string) (instruction, error) {
	parts := strings.SplitN(strings.TrimSpace(line), " is ", 2)
	if len(parts) != 2 {
		return instruction{}, fmt.Errorf("invalid instruction %q", line)
	}

	target, description := parts[0], parts[1]
	if strings.HasPrefix(description, "at ") {
		p, err := parsePoint(strings.TrimPrefix(description, "at "))
		if err != nil {
			return instruction{}, err
		}
		p.x *= 2
		p.y *= 2
		return instruction{target: target, kind: "at", point: p}, nil
	}

	if strings.HasPrefix(description, "between ") {
		ends := strings.TrimPrefix(description, "between ")
		pair := strings.Split(ends, " and ")
		if len(pair) != 2 {
			return instruction{}, fmt.Errorf("invalid between instruction %q", line)
		}
		return instruction{target: target, kind: "between", a: pair[0], b: pair[1]}, nil
	}

	fromParts := strings.Split(description, " from ")
	if len(fromParts) == 2 {
		offsetParts := strings.Split(fromParts[0], ",")
		if len(offsetParts) != 2 {
			return instruction{}, fmt.Errorf("invalid offset %q", fromParts[0])
		}
		dx, err := strconv.Atoi(offsetParts[0])
		if err != nil {
			return instruction{}, fmt.Errorf("invalid x offset %q", offsetParts[0])
		}
		dy, err := strconv.Atoi(offsetParts[1])
		if err != nil {
			return instruction{}, fmt.Errorf("invalid y offset %q", offsetParts[1])
		}
		dx *= 2
		dy *= 2
		return instruction{target: target, kind: "from", a: fromParts[1], dx: dx, dy: dy}, nil
	}

	return instruction{}, fmt.Errorf("invalid instruction %q", line)
}

func setPoint(points map[string]point, name string, p point) error {
	if known, exists := points[name]; exists {
		if known != p {
			return fmt.Errorf("location %s has conflicting coordinates: %v and %v", name, known, p)
		}
		return nil
	}
	points[name] = p
	return nil
}

func formatCoordinate(value int) string {
	if value%2 == 0 {
		return strconv.Itoa(value / 2)
	}
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}
	return fmt.Sprintf("%s%d.5", sign, value/2)
}

func resolveLinear(instructions []instruction) (map[string]point, error) {
	names := make(map[string]int)
	for _, ins := range instructions {
		names[ins.target] = 0
		if ins.kind == "from" || ins.kind == "between" {
			names[ins.a] = 0
			if ins.kind == "between" {
				names[ins.b] = 0
			}
		}
	}

	variables := make([]string, 0, len(names))
	for name := range names {
		variables = append(variables, name)
	}
	sort.Strings(variables)
	index := make(map[string]int, len(variables))
	for i, name := range variables {
		index[name] = i
	}

	type row struct {
		coeff [895]float64
		rhsX  float64
		rhsY  float64
	}
	rows := make([]row, 0, len(instructions))
	for _, ins := range instructions {
		var r row
		switch ins.kind {
		case "at":
			r.coeff[index[ins.target]] = 1
			r.rhsX = float64(ins.point.x)
			r.rhsY = float64(ins.point.y)
		case "from":
			r.coeff[index[ins.target]] = 1
			r.coeff[index[ins.a]] -= 1
			r.rhsX = float64(ins.dx)
			r.rhsY = float64(ins.dy)
		case "between":
			r.coeff[index[ins.target]] = 2
			r.coeff[index[ins.a]] -= 1
			r.coeff[index[ins.b]] -= 1
		}
		rows = append(rows, r)
	}

	rank := 0
	pivots := make([]int, 0)
	for column := 0; column < len(variables) && rank < len(rows); column++ {
		pivot := -1
		for i := rank; i < len(rows); i++ {
			if abs(rows[i].coeff[column]) > 1e-9 {
				pivot = i
				break
			}
		}
		if pivot < 0 {
			continue
		}
		rows[rank], rows[pivot] = rows[pivot], rows[rank]

		scale := rows[rank].coeff[column]
		for c := 0; c < len(variables); c++ {
			rows[rank].coeff[c] /= scale
		}
		rows[rank].rhsX /= scale
		rows[rank].rhsY /= scale

		for i := 0; i < len(rows); i++ {
			if i == rank {
				continue
			}
			factor := rows[i].coeff[column]
			if abs(factor) <= 1e-9 {
				continue
			}
			for c := 0; c < len(variables); c++ {
				rows[i].coeff[c] -= factor * rows[rank].coeff[c]
			}
			rows[i].rhsX -= factor * rows[rank].rhsX
			rows[i].rhsY -= factor * rows[rank].rhsY
		}
		pivots = append(pivots, column)
		rank++
	}

	for _, r := range rows {
		nonzero := false
		for c := 0; c < len(variables); c++ {
			if abs(r.coeff[c]) > 1e-9 {
				nonzero = true
				break
			}
		}
		if !nonzero && (abs(r.rhsX) > 1e-9 || abs(r.rhsY) > 1e-9) {
			return nil, fmt.Errorf("location instructions are inconsistent")
		}
	}

	points := make(map[string]point)
	for i, column := range pivots {
		x := int(nearestInteger(rows[i].rhsX))
		y := int(nearestInteger(rows[i].rhsY))
		points[variables[column]] = point{x: x, y: y}
	}
	return points, nil
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

func nearestInteger(value float64) float64 {
	if value >= 0 {
		return float64(int(value + 0.5))
	}
	return float64(int(value - 0.5))
}

func resolve(instructions []instruction) (map[string]point, error) {
	points := make(map[string]point)

	for {
		changed := false
		for _, ins := range instructions {
			var candidate point
			resolve := false

			switch ins.kind {
			case "at":
				candidate = ins.point
				resolve = true
			case "from":
				base, exists := points[ins.a]
				if exists {
					candidate = point{x: base.x + ins.dx, y: base.y + ins.dy}
					resolve = true
				} else if target, exists := points[ins.target]; exists {
					candidate = point{x: target.x - ins.dx, y: target.y - ins.dy}
					if err := setPoint(points, ins.a, candidate); err != nil {
						return nil, err
					}
					changed = true
				}
			case "between":
				a, aExists := points[ins.a]
				b, bExists := points[ins.b]
				if aExists && bExists {
					candidate = point{x: (a.x + b.x) / 2, y: (a.y + b.y) / 2}
					resolve = true
				} else if target, targetExists := points[ins.target]; targetExists {
					if aExists {
						candidate = point{x: 2*target.x - a.x, y: 2*target.y - a.y}
						if err := setPoint(points, ins.b, candidate); err != nil {
							return nil, err
						}
						changed = true
					} else if bExists {
						candidate = point{x: 2*target.x - b.x, y: 2*target.y - b.y}
						if err := setPoint(points, ins.a, candidate); err != nil {
							return nil, err
						}
						changed = true
					}
				}
			}

			if resolve {
				before, exists := points[ins.target]
				if err := setPoint(points, ins.target, candidate); err != nil {
					return nil, err
				}
				if !exists || before != candidate {
					if exists {
						changed = false
					} else {
						changed = true
					}
				}
			}
		}
		if !changed {
			break
		}
	}

	return points, nil
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt:", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var instructions []instruction
	for scanner.Scan() {
		ins, err := parseInstruction(scanner.Text())
		if err != nil {
			fmt.Println("Error parsing input:", err)
			os.Exit(1)
		}
		instructions = append(instructions, ins)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
		os.Exit(1)
	}

	points, err := resolveLinear(instructions)
	if err != nil {
		fmt.Println("Error resolving locations:", err)
		os.Exit(1)
	}

	shovel, exists := points["SHOVEL"]
	if !exists {
		fmt.Println("Error: SHOVEL location could not be resolved")
		os.Exit(1)
	}
	x, exists := points["X"]
	if !exists {
		fmt.Println("Error: X location could not be resolved")
		os.Exit(1)
	}

	fmt.Println("Part 1:", fmt.Sprintf("%s,%s", formatCoordinate(shovel.x), formatCoordinate(shovel.y)))
	fmt.Println("Part 2:", fmt.Sprintf("%s,%s", formatCoordinate(x.x), formatCoordinate(x.y)))
}
