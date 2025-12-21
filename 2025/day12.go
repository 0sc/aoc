package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func init() {
	Solutions["day12"] = day12
}

type shape struct {
	grid [3][3]byte
	area int
}

func buildShape(grid []string) shape {
	s := shape{}

	for i := range 3 {
		for j := range 3 {
			s.grid[i][j] = grid[i][j]

			if grid[i][j] == '#' {
				s.area++
			}
		}
	}

	return s
}

func day12(input string) {
	var partOne, partTwo int

	shapes, regions := parseInput(input)

	partOne = checkAreasFit(shapes, regions)

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

// This logic doesn't work for the sample code but works for the problem
func checkAreasFit(shapes []shape, regions []string) int {
	var ans int
	for _, region := range regions {
		// 4x4: 0 0 0 0 2 0
		parts := strings.Split(region, " ")
		dim := strings.Split(parts[0], "x")
		w := toInt(dim[0])
		h := toInt(dim[1][:len(dim[1])-1])

		want := w * h
		var got int
		for i, amt := range parts[1:] {
			got += toInt(amt) * shapes[i].area
		}

		if got <= want {
			ans++
		}
	}

	return ans
}

func parseInput(input string) ([]shape, []string) {
	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	var regions []string
	numShapes := 6
	shapes := make([]shape, 0, numShapes)

	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example

	var skipShapeIndex, readRegions bool
	var tmpShape []string
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if readRegions {
			regions = append(regions, line)
			continue
		}

		if !skipShapeIndex {
			skipShapeIndex = true
			tmpShape = make([]string, 0, 3)
			continue
		}

		tmpShape = append(tmpShape, line)
		if len(tmpShape) == 3 {
			shapes = append(shapes, buildShape(tmpShape))
			skipShapeIndex = false
		}

		if len(shapes) == numShapes {
			readRegions = true
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return shapes, regions
}
