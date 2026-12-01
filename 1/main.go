package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func readFile(fname string) (nums []int, err error) {
	b, err := os.ReadFile(fname)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(b), "\n")

	nums = make([]int, 0, len(lines))

	for _, l := range lines {
		if len(l) == 0 {
			continue
		}
		n, err := strconv.Atoi(l)
		if err != nil {
			return nil, err
		}
		nums = append(nums, n)
	}

	return nums, nil
}

func countFreq(nums []int) (map[int]int, error) {
	freq := make(map[int]int)
	for _, num := range nums {
		freq[num] = freq[num] + 1
	}

	return freq, nil
}

func sortMap(freq map[int]int) {
	type kv struct {
		key   int
		value int
	}

	pairs := make([]kv, 0, len(freq))

	for k, v := range freq {
		pairs = append(pairs, kv{k, v})
	}

	slices.SortFunc(pairs, func(a, b kv) int {
		if a.value != b.value {
			return cmp.Compare(b.value, a.value)
		}
		return cmp.Compare(a.key, b.key)
	})

	// for _, p := range pairs {
	// 	fmt.Println(p.key, p.value)
	// }

	mul := 1
	// for _, p := range pairs[:min(3, len(pairs))] {
	for _, p := range pairs[max(0, len(pairs)-3):] { // part 2
		fmt.Println(p.key, p.value)
		mul = mul * p.key
	}

	fmt.Println(mul) // hurray
}

func main() {
	fmt.Println("aoc26-1")
	nums, err := readFile("input.txt")
	if err != nil {
		panic(err)
	}
	// fmt.Println(len(nums))
	freq, _ := countFreq(nums)
	// fmt.Println(freq)

	sortMap(freq)
}
