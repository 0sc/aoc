package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func init() {
	Solutions["day5"] = day5
}

type valRange[T cmp.Ordered] [2]T

func (vr valRange[T]) start() T { return vr[0] }
func (vr valRange[T]) end() T   { return vr[1] }

func day5(input string) {
	var partOne, partTwo int

	in, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	var isIngredient bool
	var idRanges []valRange[int]
	var ingredients []int

	scanner := bufio.NewScanner(in)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	for scanner.Scan() {
		line := scanner.Text()
		// fmt.Println(line)
		if line == "" {
			isIngredient = true
			continue
		}

		if isIngredient {
			ingredients = append(ingredients, toInt(line))
			continue
		}

		parts := strings.Split(line, "-")
		idRanges = append(idRanges, [2]int{toInt(parts[0]), toInt(parts[1])})
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	sortIngredientRange(idRanges)
	merged := mergeOverlaps(idRanges)

	// fmt.Println("ingredients", ingredients)
	// fmt.Println("ranges", idRanges)
	// fmt.Println("merged", merged)

	partOne = countFresh(ingredients, merged)
	partTwo = countFreshIDs(merged) + len(merged)

	// fmt.Println("altval", countLiteral(merged))

	fmt.Printf("Part1: %d, Part2: %d\n", partOne, partTwo)
}

func countFresh[T cmp.Ordered](ingr []T, idRngs []valRange[T]) int {
	// fmt.Println("1 is found in:", rangeBSearch(T(1), idRngs))
	// fmt.Println("3 is found in:", rangeBSearch(T(3), idRngs))
	// fmt.Println("9 is found in:", rangeBSearch(T(9), idRngs))
	// fmt.Println("11 is found in:", rangeBSearch(T(11), idRngs))
	// fmt.Println("20 is found in:", rangeBSearch(T(20), idRngs))
	// fmt.Println("21 is found in:", rangeBSearch(T(21), idRngs))
	var ans int
	for _, v := range ingr {
		if rangeBSearch(v, idRngs) > -1 {
			ans += 1
		}
	}

	return ans
}

func countFreshIDs(idRngs []valRange[int]) int {
	var ans int
	for _, v := range idRngs {
		ans += v.end() - v.start()
	}

	return ans
}

func sortIngredientRange[T cmp.Ordered](rng []valRange[T]) {
	slices.SortFunc(rng, func(a, b valRange[T]) int {
		v := cmp.Compare(a[0], b[0])
		if v == 0 {
			v = cmp.Compare(a[1], b[1])
		}

		return v
	})
}

func mergeOverlaps[T cmp.Ordered](rng []valRange[T]) []valRange[T] {
	stack := []valRange[T]{rng[0]}
	for i := 1; i < len(rng); i++ {
		l := len(stack) - 1
		if stack[l][1] >= rng[i][0] {
			stack[l] = valRange[T]{
				min(stack[l].start(), rng[i].start()),
				max(stack[l].end(), rng[i].end()),
			}
			continue
		}

		stack = append(stack, rng[i])
	}

	return stack
}

func rangeBSearch[T cmp.Ordered](val T, rngs []valRange[T]) int {
	l, r := 0, len(rngs)
	for l < r {
		m := (l + r) / 2
		// fmt.Println("left", l, "right", r, "chekcing", val)
		vr := rngs[m]
		// fmt.Println("left", l, "right", r, "chekcing", val, "between", vr)
		if vr.start() <= val && vr.end() >= val {
			return m
		}

		if val < vr.start() {
			r = m
			continue
		}

		l = m + 1
	}

	return -1
}
