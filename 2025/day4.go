package main

import (
	"bufio"
	"fmt"
	"iter"
	"log"
	"os"
)

func init() {
	Solutions["day4"] = day4
}

func day4(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	var grid [][]byte
	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, []byte(line))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	partOne = countAccessible(grid)
	partTwo = countRecursiveAccessibile(grid)

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func countAccessible(grid [][]byte) int {
	var ans int
	for r, row := range grid {
		for c := range row {
			if row[c] == '.' {
				continue
			}

			if isAccessible(grid, r, c) {
				ans += 1
			}
		}
	}

	return ans
}

func countRecursiveAccessibile(grid [][]byte) int {
	type pos struct{ row, col int }
	queue := []pos{}
	for r, row := range grid {
		for c := range row {
			if row[c] == '.' {
				continue
			}

			if isAccessible(grid, r, c) {
				queue = append(queue, pos{row: r, col: c})

				grid[r][c] = 'X'
			}
		}
	}

	var ans int
	for i := 0; i < len(queue); i++ {
		ans += 1
		cur := queue[i]

		// check for neighbours that are now eligible
		for rr, cc := range neighbours(cur.row, cur.col, len(grid), len(grid[cur.col])) {
			if grid[rr][cc] != '@' {
				continue
			}

			if isAccessible(grid, rr, cc) {
				queue = append(queue, pos{row: rr, col: cc})

				grid[rr][cc] = 'X'
			}
		}
	}

	return ans
}

func isAccessible(grid [][]byte, r, c int) bool {
	// TODO: maybe count '.' instead
	var count int
	for rr, cc := range neighbours(r, c, len(grid), len(grid[r])) {
		if grid[rr][cc] == '@' {
			count += 1
		}
	}

	return count < 4
}

func neighbours(row, col, maxRow, maxCol int) iter.Seq2[int, int] {
	opts := [...][2]int{
		{row - 1, col},     // top
		{row + 1, col},     // bottom
		{row, col - 1},     // left
		{row, col + 1},     // right
		{row - 1, col - 1}, // topLeft
		{row - 1, col + 1}, // topRight
		{row + 1, col - 1}, // bottomLeft
		{row + 1, col + 1}, // bottomRight
	}

	return func(yield func(int, int) bool) {
		for _, opt := range opts {
			r, c := opt[0], opt[1]
			if r < 0 || r >= maxRow || c < 0 || c >= maxCol {
				continue
			}

			if !yield(r, c) {
				return
			}
		}
	}
}
