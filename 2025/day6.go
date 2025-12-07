package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func init() {
	Solutions["day6"] = day6
}

// This is sensitive to spaces in the input file
// It's possible that vscode's auto trim might mess with the input fiel.
func day6(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	lines := []string{}
	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	grid := toGrid(lines)

	partOne = solveCephalopodMath(grid, evalRow)
	partTwo = solveCephalopodMath(grid, evalRow2)

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func toGrid(lines []string) [][]string {
	n := len(lines)
	opsLine := lines[n-1]

	var widths []int
	var i int
	for j := 1; j < len(opsLine); j++ {
		if opsLine[j] == ' ' {
			continue
		}

		widths = append(widths, j-i-1)
		i = j
	}

	widths = append(widths, len(opsLine)-i)

	grid := make([][]string, n)
	for i, line := range lines {
		grid[i] = make([]string, len(widths))

		var j int
		for w, width := range widths {
			grid[i][w] = line[j : j+width]
			j += width + 1 // skip col separator
		}
	}

	return grid
}

func solveCephalopodMath(grid [][]string, evalFn func(grid [][]string, col int) int) int {
	var ans int
	l := len(grid[0])
	for c := range l {
		ans += evalFn(grid, c)
	}

	return ans
}

func evalRow(grid [][]string, col int) int {
	n := len(grid)
	op := doMathOp(grid[n-1][col])

	var ans int
	for i := range n - 1 {
		ans = op(grid[i][col])
	}

	return ans
}

func evalRow2(grid [][]string, col int) int {
	n := len(grid)

	nums := make([][]rune, len(grid[0][col]))
	for i := range n - 1 { // each row
		for j, r := range grid[i][col] {
			nums[j] = append(nums[j], r)
		}
	}

	var ans int
	op := doMathOp(grid[n-1][col])
	for _, num := range nums {
		ans = op(string(num))
	}

	return ans

}

func doMathOp(op string) func(val string) int {
	var agg int
	add := func(val int) { agg += val }
	mul := func(val int) { agg *= val }

	fn := add
	if strings.TrimSpace(op) == "*" {
		agg = 1
		fn = mul
	}

	return func(val string) int {
		fn(toInt(strings.TrimSpace(val)))
		return agg
	}
}
