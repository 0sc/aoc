package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func init() {
	Solutions["day7"] = day7
}

func day7(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	var lines []string

	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	s := strings.Index(lines[0], "S")
	partOne = countBeamSplits(1, s, lines)
	partTwo = countTimelines(1, s, lines, map[int]int{})

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func countBeamSplits(row, col int, lines []string) int {
	type pos struct{ row, col int }
	queue := []pos{{row: row, col: col}}

	n := len(lines)
	seen := map[int]bool{}
	key := func(row, col int) int { return row*n + col }

	var count int
	for i := 0; i < len(queue); i++ {
		cell := queue[i]
		// move from item to next split or end
		for r := cell.row; r < n; r++ {
			k := key(r, cell.col)
			if seen[k] {
				break
			}

			if lines[r][cell.col] == '.' {
				seen[k] = true
				continue
			}

			left, right := pos{row: r, col: cell.col - 1}, pos{row: r, col: cell.col + 1}
			count++

			queue = append(queue, left, right)

			// ideally we should also check bounds on left and right
			// but based on the given input splits wouldn't go out of bounds
			break
		}
	}

	return count
}

func countTimelines(row, col int, lines []string, memo map[int]int) int {
	n := len(lines)
	if row >= n {
		return 1
	}

	k := row*n + col
	if m, ok := memo[k]; ok {
		return m
	}

	// move until oob or split
	var count int
	for r := row; r < n; r++ {
		if lines[r][col] == '.' {
			continue
		}

		count = countTimelines(r, col-1, lines, memo) + countTimelines(r, col+1, lines, memo)
		break
	}

	memo[k] = max(1, count)
	return memo[k]
}
