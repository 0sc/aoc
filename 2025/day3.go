package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func init() {
	Solutions["day3"] = day3
}

func day3(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		line := scanner.Text()
		partOne += maxJoltage(line, 2)
		partTwo += maxJoltage(line, 12)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func maxJoltage(str string, size int) int {
	var ans, pos int
	for i := range size {
		pos = pickBatteries(str, pos, size-i-1)
		ans = (ans * 10) + int(str[pos]-'0')

		pos += 1
	}

	return ans
}

func pickBatteries(str string, from int, offset int) int {
	n := len(str)
	for i := from; i < n-offset; i++ {
		if str[i] == '9' {
			from = i
			break
		}

		if str[i] > str[from] {
			from = i
		}
	}

	return from
}
