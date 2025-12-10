package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func init() {
	Solutions["day8"] = day8
}

type point3d struct{ x, y, z int }

func pointFrom(segs []string) point3d {
	x, _ := strconv.Atoi(segs[0])
	y, _ := strconv.Atoi(segs[1])
	z, _ := strconv.Atoi(segs[2])

	return point3d{x, y, z}
}

func day8(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	isExample := strings.Contains(input, "example")

	var points []point3d
	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		line := scanner.Text()
		points = append(points, pointFrom(strings.Split(line, ",")))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	dists := calcDistances(points)

	k := 1000
	if isExample {
		k = 10
	}
	partOne = connectClosestKpairs(k, points, dists)
	partTwo = lastConnectedPair(points, dists)

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func connectClosestKpairs(k int, points []point3d, dists []distance) int {
	n := len(points)
	ds := newDset(n)

	for i := range k {
		dist := dists[i]
		ds.union(dist.a, dist.b)
	}

	slices.Sort(ds.size)
	ans := 1
	for i := range 3 {
		ans *= ds.size[n-i-1]
	}

	return ans
}

func lastConnectedPair(points []point3d, dists []distance) int {
	n := len(points)
	ds := newDset(n)

	for _, dist := range dists {
		ds.union(dist.a, dist.b)
		if ds.count == 1 {
			return points[dist.a].x * points[dist.b].x
		}
	}

	return -1
}

type distance struct {
	val  float64
	a, b int
}

func calcDistances(points []point3d) []distance {
	n := len(points)
	dists := make([]distance, 0, n*n)
	for i := range points {
		for j := i + 1; j < n; j++ {
			dists = append(dists, distance{a: i, b: j, val: calcDistance(points[i], points[j])})
		}
	}

	slices.SortFunc(dists, func(d1, d2 distance) int { return cmp.Compare(d1.val, d2.val) })

	return dists
}

func calcDistance(a, b point3d) float64 {
	dx := a.x - b.x
	dy := a.y - b.y
	dz := a.z - b.z

	return math.Sqrt(float64(dx*dx + dy*dy + dz*dz))
}

type dset struct {
	circuit []int
	size    []int
	count   int
}

func newDset(n int) *dset {
	circuit := make([]int, n)
	size := make([]int, n)
	for i := range n {
		circuit[i] = i
		size[i] = 1
	}

	return &dset{circuit: circuit, size: size, count: n}
}

func (ds *dset) find(x int) int {
	if c := ds.circuit[x]; c != x {
		ds.circuit[x] = ds.find(c)
	}

	return ds.circuit[x]
}

func (ds *dset) union(x int, y int) bool {
	px, py := ds.find(x), ds.find(y)
	if px == py {
		return false
	}

	if ds.size[px] < ds.size[py] {
		px, py = py, px
	}

	ds.circuit[py] = px
	ds.size[px] += ds.size[py]
	ds.size[py] = 0
	ds.count -= 1

	return true
}
