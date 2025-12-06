package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func init() {
	Solutions["day2"] = day2
}

func day2(input string) {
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
		idRanges := strings.Split(line, ",")
		for _, rng := range idRanges {
			partOne += countInvalid(rng)
			partTwo += solvePartTwo(rng)
		}
		fmt.Println(line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func countInvalid(rng string) int {
	r := strings.Split(rng, "-")
	from, to := r[0], r[1]

	start := toInt(from)
	end := toInt(to)

	// get the starting val
	str := from[:max(len(from)/2, 1)]
	cur := toInt(str)
	double := func(v int) int {
		mul := math.Floor(math.Log10(float64(v))) + 1
		return (v * intPow10(int(mul))) + v
	}

	var ans int
	for {
		d := double(cur)
		if d < start {
			cur += 1
			continue
		}

		if d > end {
			break
		}

		ans += d
		cur += 1
	}

	return ans
}

func solvePartTwo(rng string) int {
	r := strings.Split(rng, "-")
	from, to := r[0], r[1]

	start := toInt(from)
	end := toInt(to)

	var ans int
	for ; start <= end; start++ {
		if invalid(strconv.Itoa(start)) {
			ans += start
		}
	}

	return ans
}

func invalid(str string) bool {
	l := len(str)

	for i := 1; i < l; i++ {
		if l/i == 1 {
			break
		}

		// not a clean separation
		if l%i != 0 {
			continue
		}

		inv := true

		rep := str[:i]

		for j := i; j < l; j += i {
			if str[j:j+i] != rep {
				inv = false
				break
			}
		}

		if inv {
			return true
		}
	}

	return false
}

func toInt(str string) int {
	v, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}

	return v
}

func intPow10(n int) int {
	return int(math.Pow10(n))
}
