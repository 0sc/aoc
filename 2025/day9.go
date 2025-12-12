package main

import (
	"bufio"
	"fmt"
	"image"
	"log"
	"os"
	"strconv"
	"strings"
)

func init() {
	Solutions["day9"] = day9
}

func point2dFrom(segs []string) image.Point {
	x, _ := strconv.Atoi(segs[0])
	y, _ := strconv.Atoi(segs[1])

	return image.Point{X: x, Y: y}
}

func day9(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	var points []image.Point
	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		line := scanner.Text()
		points = append(points, point2dFrom(strings.Split(line, ",")))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	partOne = largestArea(points)
	partTwo = largestNoOverlap(points)

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func largestArea(points []image.Point) int {
	var ans int
	for i := range points {
		for j := i + 1; j < len(points); j++ {
			ans = max(ans, areaBetweenTwoPoints(points[i], points[j]))
		}
	}

	return ans
}

// https://github.com/mnml/aoc/blob/main/2025/09/1.go
func largestNoOverlap(points []image.Point) int {
	var rects []image.Rectangle
	var lines []image.Rectangle

	for i := range points {
		for j := i + 1; j < len(points); j++ {
			rects = append(rects, image.Rectangle{points[i], points[j]}.Canon())
		}

		if i > 1 {
			lines = append(lines, image.Rectangle{points[i-1], points[i]}.Canon())
		}
	}

	lines = append(lines, image.Rectangle{points[0], points[len(points)-1]}.Canon())

	var ans int
	for _, r := range rects {
		r.Max = r.Max.Add(image.Point{1, 1})
		area := r.Dx() * r.Dy()

		var overlap bool
		for _, l := range lines {
			l.Max = l.Max.Add(image.Point{1, 1})
			if l.Overlaps(r.Inset(1)) {
				overlap = true
				break
			}
		}

		if !overlap {
			ans = max(ans, area)
		}
	}

	return ans
}

func areaBetweenTwoPoints(a, b image.Point) int {
	return (abs(a.X-b.X) + 1) * (abs(a.Y-b.Y) + 1)
}
