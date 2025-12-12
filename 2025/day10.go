package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func init() {
	Solutions["day10"] = day10
}

// courtsey: https://github.com/bendiscz/aoc/blob/master/2025/10/2025-10.go
type machine struct {
	lights  int
	buttons []int
	joltage []int
}

func day10(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	var machines []machine
	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		line := scanner.Text()
		machines = append(machines, buildMachine(line))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for _, m := range machines {
		partOne += findMinPressesToLight(m)
		partTwo += findMinPressesToJoltage(m)
	}

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func findMinPressesToLight(m machine) int {
	best := math.MaxInt
	for c := 0; c < 1<<len(m.buttons); c++ {
		x, n := 0, 0
		for i, b := range m.buttons {
			if c&(1<<i) != 0 {
				x = x ^ b
				n++
			}
		}
		if x == m.lights {
			best = min(best, n)
		}
	}

	return best
}

const (
	N   = 13
	EPS = 1e-8
)

// a_0*x_0 + a_1*x_1 + ... + a_N*x_N + b = 0
type linear struct {
	a [N]float64
	b float64
}

type variable struct {
	expr linear
	free bool
	val  int
	max  int
}

func findMinPressesToJoltage(m machine) int {
	vars := make([]variable, len(m.buttons))
	for i := range vars {
		vars[i].max = math.MaxInt
	}

	eqs := make([]linear, len(m.joltage))
	for i, jolt := range m.joltage {
		eq := linear{b: float64(-jolt)}
		for j, b := range m.buttons {
			if b&(1<<i) != 0 {
				eq.a[j] = 1
				vars[j].max = min(vars[j].max, jolt)
			}
		}
		eqs[i] = eq
	}

	for i := range vars {
		vars[i].free = true

		for _, eq := range eqs {
			if expr, ok := extract(eq, i); ok {
				vars[i].free = false
				vars[i].expr = expr

				for j := range eqs {
					eqs[j] = substitute(eqs[j], i, expr)
				}

				break
			}
		}
	}

	free := []int(nil)
	for i, v := range vars {
		if v.free {
			free = append(free, i)
		}
	}

	best, _ := evalRecursive(vars, free, 0)
	return best
}

func evalRecursive(vars []variable, free []int, index int) (int, bool) {
	if index == len(free) {
		vals := [N]int{}
		total := 0

		for i := len(vars) - 1; i >= 0; i-- {
			x := eval(vars[i], vals)
			if x < -EPS || math.Abs(x-math.Round(x)) > EPS {
				return 0, false
			}
			vals[i] = int(math.Round(x))
			total += vals[i]
		}

		return total, true
	}

	best, found := math.MaxInt, false
	for x := 0; x <= vars[free[index]].max; x++ {
		vars[free[index]].val = x
		total, ok := evalRecursive(vars, free, index+1)

		if ok {
			found = true
			best = min(best, total)
		}
	}

	return best, found
}

func extract(lin linear, index int) (linear, bool) {
	a := -lin.a[index]
	if math.Abs(a) < EPS {
		return linear{}, false
	}

	r := linear{b: lin.b / a}
	for i := 0; i < N; i++ {
		if i != index {
			r.a[i] = lin.a[i] / a
		}
	}
	return r, true
}

func substitute(lin linear, index int, expr linear) linear {
	r := linear{}

	a := lin.a[index]
	lin.a[index] = 0

	for i := 0; i < N; i++ {
		r.a[i] = lin.a[i] + a*expr.a[i]
	}
	r.b = lin.b + a*expr.b
	return r
}

func eval(v variable, vals [N]int) float64 {
	if v.free {
		return float64(v.val)
	}

	x := v.expr.b
	for i := 0; i < N; i++ {
		x += v.expr.a[i] * float64(vals[i])
	}
	return x
}

// [.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}
func buildMachine(line string) machine {
	parts := strings.Split(line, " ")

	m := machine{}
	n := len(parts)
	for i := 1; i < len(parts[0])-1; i++ { // lights
		if parts[0][i] == '#' {
			m.lights |= 1 << (i - 1)
		}
	}

	js := parts[n-1]
	jolts := strings.Split(js[1:len(js)-1], ",") // jolts

	m.joltage = make([]int, len(jolts))
	for i, j := range jolts {
		val, err := strconv.Atoi(j)
		if err != nil {
			panic(fmt.Errorf("failed to parse jolts: %s, %w", j, err))
		}

		m.joltage[i] = val
	}

	for _, b := range parts[1 : n-1] { // buttons
		b = b[1 : len(b)-1]
		var button int
		for _, x := range strings.Split(b, ",") {
			v, err := strconv.Atoi(x)
			if err != nil {
				panic(err)
			}

			button |= 1 << v
		}
		m.buttons = append(m.buttons, button)
	}

	return m
}
