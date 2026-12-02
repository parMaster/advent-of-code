package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func solve(file string) (p1, p2 int) {
	m := map[int]int{}
	in, _ := os.ReadFile(file)
	for l := range strings.SplitSeq(string(in), "\n") {
		if d, err := strconv.Atoi(l); err == nil {
			m[d] += 1
		}
	}

	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, func(a, b int) int { return cmp.Compare(m[a], m[b]) })

	n := len(keys)
	p1 = keys[0] * keys[1] * keys[2]
	p2 = keys[n-1] * keys[n-2] * keys[n-3]

	return p1, p2
}

func main() {
	start := time.Now()
	fmt.Println("Day 01: Dusty Shed")
	p1, p2 := solve("input.txt")
	// p1, p2 := solve("input-pub.txt")
	fmt.Println("\tPart One:", p1) // 609261609
	fmt.Println("\tPart Two:", p2) // 136550880
	fmt.Printf("Done in %.3f seconds \n", time.Since(start).Seconds())
}
