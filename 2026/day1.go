package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func init() {
	Solutions["day1"] = day1
}

func day1(input string) {
	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	tally := map[string]int{}
	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		line := scanner.Text()
		tally[line]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	ids := slices.Collect(maps.Keys(tally))
	slices.SortFunc(ids, func(a, b string) int { return cmp.Compare(tally[a], tally[b]) })

	n := len(ids)
	partOne := toInt(ids[n-1]) * toInt(ids[n-2]) * toInt(ids[n-3])
	partTwo := toInt(ids[0]) * toInt(ids[1]) * toInt(ids[2])

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func toInt(v string) int {
	r, err := strconv.Atoi(v)
	if err != nil {
		panic(err)
	}

	return r
}
