package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type point struct {
	x int
	y int
}

func middleOfGrid(adjacency map[int][]int) (int, error) {
	bestDistance := len(adjacency) + 1
	middle := 0
	bestCount := 0

	for start := range adjacency {
		distances := map[int]int{start: 0}
		queue := []int{start}
		eccentricity := 0

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			for _, neighbor := range adjacency[current] {
				if _, visited := distances[neighbor]; visited {
					continue
				}
				distances[neighbor] = distances[current] + 1
				if distances[neighbor] > eccentricity {
					eccentricity = distances[neighbor]
				}
				queue = append(queue, neighbor)
			}
		}

		if len(distances) != len(adjacency) {
			return 0, fmt.Errorf("light %d is in a disconnected component", start)
		}
		if eccentricity < bestDistance {
			bestDistance = eccentricity
			middle = start
			bestCount = 1
		} else if eccentricity == bestDistance {
			bestCount++
		}
	}
	if bestCount != 1 {
		return 0, fmt.Errorf("multiple lights are in the middle")
	}

	return middle, nil
}

func readAdjacency(scanner *bufio.Scanner) (map[int][]int, error) {
	adjacency := make(map[int][]int)

	for scanner.Scan() {
		parts := strings.SplitN(strings.TrimSpace(scanner.Text()), "-", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid instruction %q", scanner.Text())
		}

		light, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("invalid light ID %q", parts[0])
		}
		if _, exists := adjacency[light]; !exists {
			adjacency[light] = nil
		}

		for _, value := range strings.Split(parts[1], ",") {
			neighbor, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				return nil, fmt.Errorf("invalid neighboring light ID %q", value)
			}
			if !containsInt(adjacency[light], neighbor) {
				adjacency[light] = append(adjacency[light], neighbor)
			}
			if _, exists := adjacency[neighbor]; !exists {
				adjacency[neighbor] = nil
			}
			if !containsInt(adjacency[neighbor], light) {
				adjacency[neighbor] = append(adjacency[neighbor], light)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return adjacency, nil
}

func containsInt(values []int, wanted int) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func shortestDistances(adjacency map[int][]int, start int) map[int]int {
	distances := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighbor := range adjacency[current] {
			if _, visited := distances[neighbor]; visited {
				continue
			}
			distances[neighbor] = distances[current] + 1
			queue = append(queue, neighbor)
		}
	}

	return distances
}

func transformPoint(p point, transform int) point {
	switch transform {
	case 0:
		return p
	case 1:
		return point{x: p.y, y: p.x}
	case 2:
		return point{x: 40 - p.x, y: p.y}
	case 3:
		return point{x: p.x, y: 40 - p.y}
	case 4:
		return point{x: 40 - p.x, y: 40 - p.y}
	case 5:
		return point{x: 40 - p.y, y: 40 - p.x}
	case 6:
		return point{x: p.y, y: 40 - p.x}
	default:
		return point{x: 40 - p.y, y: p.x}
	}
}

func coordinatesForLight2026(adjacency map[int][]int) (point, error) {
	targets := map[int]point{
		1: {x: 47, y: 30},
		2: {x: 29, y: 59},
		3: {x: 56, y: 35},
	}

	for corner := range adjacency {
		if len(adjacency[corner]) != 2 {
			continue
		}

		distances := shortestDistances(adjacency, corner)
		opposite := -1
		for light, distance := range distances {
			if len(adjacency[light]) == 2 && distance == 80 {
				opposite = light
				break
			}
		}
		if opposite < 0 {
			continue
		}

		otherCorners := make(map[int]bool)
		for light := range adjacency {
			if len(adjacency[light]) == 2 && light != corner && light != opposite {
				otherCorners[light] = true
			}
		}

		domains := make(map[int]map[point]bool)
		for light := range adjacency {
			domain := make(map[point]bool)
			distance := distances[light]

			switch {
			case light == corner:
				domain[point{}] = true
			case light == opposite:
				domain[point{x: 40, y: 40}] = true
			case otherCorners[light]:
				domain[point{x: 40, y: 0}] = true
				domain[point{x: 0, y: 40}] = true
			case len(adjacency[light]) == 3:
				for x := 0; x <= 40; x++ {
					for y := 0; y <= 40; y++ {
						if x+y == distance && (x == 0 || x == 40 || y == 0 || y == 40) {
							domain[point{x: x, y: y}] = true
						}
					}
				}
			default:
				for x := 1; x < 40; x++ {
					for y := 1; y < 40; y++ {
						if x+y == distance {
							domain[point{x: x, y: y}] = true
						}
					}
				}
			}
			domains[light] = domain
		}

		neighbors := adjacency[corner]
		if len(neighbors) < 2 {
			continue
		}
		domains[neighbors[0]] = map[point]bool{{x: 1, y: 0}: true}
		domains[neighbors[1]] = map[point]bool{{x: 0, y: 1}: true}

		for {
			changed := false
			for light, domain := range domains {
				nextDomain := make(map[point]bool)
				for candidate := range domain {
					supported := true
					for _, neighbor := range adjacency[light] {
						hasSupport := false
						for neighborPoint := range domains[neighbor] {
							dx := candidate.x - neighborPoint.x
							dy := candidate.y - neighborPoint.y
							if dx < 0 {
								dx = -dx
							}
							if dy < 0 {
								dy = -dy
							}
							if dx+dy == 1 {
								hasSupport = true
								break
							}
						}
						if !hasSupport {
							supported = false
							break
						}
					}
					if supported {
						nextDomain[candidate] = true
					}
				}
				if len(nextDomain) != len(domain) {
					domains[light] = nextDomain
					changed = true
				}
			}
			if !changed {
				break
			}
		}

		for transform := 0; transform < 8; transform++ {
			anchor1 := onlyPoint(domains[1])
			anchor1 = transformPoint(anchor1, transform)
			translateX := targets[1].x - anchor1.x
			translateY := targets[1].y - anchor1.y

			matches := true
			for _, light := range []int{1, 2, 3} {
				p := onlyPoint(domains[light])
				p = transformPoint(p, transform)
				p.x += translateX
				p.y += translateY
				if p != targets[light] {
					matches = false
					break
				}
			}
			if matches {
				p := onlyPoint(domains[2026])
				p = transformPoint(p, transform)
				p.x += translateX
				p.y += translateY
				return p, nil
			}
		}
	}

	return point{}, fmt.Errorf("could not orient the lighting grid")
}

func onlyPoint(domain map[point]bool) point {
	for p := range domain {
		return p
	}
	return point{}
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt:", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	adjacency, err := readAdjacency(scanner)
	if err != nil {
		fmt.Println("Error parsing input:", err)
		os.Exit(1)
	}

	middle, err := middleOfGrid(adjacency)
	if err != nil {
		fmt.Println("Error finding middle:", err)
		os.Exit(1)
	}
	coordinates, err := coordinatesForLight2026(adjacency)
	if err != nil {
		fmt.Println("Error orienting grid:", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", middle)
	fmt.Println("Part 2:", fmt.Sprintf("%d,%d", coordinates.x, coordinates.y))
}
