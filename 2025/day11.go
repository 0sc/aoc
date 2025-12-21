package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func init() {
	Solutions["day11"] = day11
}

func day11(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	aList := map[string][]string{}
	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ": ")
		aList[parts[0]] = strings.Split(parts[1], " ")
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	partOne = countPath("you", "out", aList)
	partTwo = (countPathWithDFS(aList, "svr", "fft", map[string]int{}) * countPathWithDFS(aList, "fft", "dac", map[string]int{}) * countPathWithDFS(aList, "dac", "out", map[string]int{})) +
		(countPathWithDFS(aList, "svr", "dac", map[string]int{}) * countPathWithDFS(aList, "dac", "fft", map[string]int{}) * countPathWithDFS(aList, "fft", "out", map[string]int{}))

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func countPath(from string, to string, al map[string][]string) int {
	visited := map[string]bool{}
	queue := []string{from}

	var ans int
	for i := 0; i < len(queue); i++ {
		device := queue[i]
		if device == to {
			ans += 1
			continue
		}

		visited[device] = true
		for _, o := range al[device] {
			if visited[o] {
				continue
			}

			queue = append(queue, o)
		}
	}

	return ans
}

func countPathWithDFS(graph map[string][]string, from string, to string, cache map[string]int) int {
	if from == to {
		return 1
	}

	if cnt, ok := cache[from]; ok {
		return cnt
	}

	cnt := 0
	for _, nxt := range graph[from] {
		cnt += countPathWithDFS(graph, nxt, to, cache)
	}

	cache[from] = cnt
	return cnt
}
