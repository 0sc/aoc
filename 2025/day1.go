package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func init() {
	Solutions["day1"] = day1
}

func day1(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	pos := 50
	for scanner.Scan() {
		line := scanner.Text()
		var z int
		pos, z = rotate(pos, line)
		if pos == 0 {
			partOne += 1
		}

		partTwo += z
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func rotate(from int, by string) (int, int) {
	dir := by[0]
	val, err := strconv.Atoi(by[1:])
	if err != nil {
		panic(err)
	}

	var next, zero int
	if dir == 'R' {
		next = from + val
	} else {
		next = from - val
	}

	// https://topaz.github.io/paste/#XQAAAQDLBQAAAAAAAAA4GEiZzRd1JAeq0u88xungTX/E/RXmuOUCU57eVZFPep5vBRZxYgrQb/NB5GoSj+H5837xDFpIyHvfaSlEd96mOwluTOGyI+/AEi/s9pB6JhH4ZzY9th43zW0nCUyCd3ccGAbKO4pDYB3W6kqbfgMSg4eNOaKObD7K+v5HfLrxxbi6OIcXH5DuGpd39nQvtfDdfpc21Nf7UqN4f1HvgJ7jGV80TZ4iJhOP3umEqv9XtaFRLPps6ud6X8drnrebop7fwRPg2BQYX3J+HCSKz/Smfr7Vzztcn3BEjbYOdsZDhwHvFc3UyUa+UJ9z6Pytjq+5XTUr6caTOSjvsg8vvmbTcS9axmDYS4gmKJeRbW0LuLG5vvKbOSFAkjtO6itXF8k0OqDGju1uc2Pm4OrndECbPqrqwhDe21h7R5ML49khBIxlAPaMTPs7ZzRzf2124J6VBdnFc7vgyUnaAtGy4RDeTtSKhX5GzbhxLoZ1sjwrwTBUdLKI1E+VHt3MbwPi3WMSUrBHYQcDOXQO15UDcWMw42OmSY0NpwD9ljnhdDmxVWhbd5EGhUtsZojWc6/IMmrjb9UZzXfp/RTc/S/20KhCjikBb3WN83SuBd9HCZxhKtWbrxhcZh+RX3Olk/sNHSL/hiNgAA==
	if next == 0 || from*next < 0 {
		zero += 1
	}

	zero += abs(next / 100)
	next %= 100

	return next, zero
}

func abs(val int) int {
	if val < 0 {
		val = 0 - val
	}

	return val
}
