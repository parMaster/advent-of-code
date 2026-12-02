package main

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"slices"
	"time"
)

var pattern string = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"

func tripLen(from, to byte) int {
	re := regexp.MustCompile(fmt.Sprintf(`(?mU)%s([a-z]+)?%s`, string(from), string(to)))
	// fmt.Println("steps", string(from), string(to), string(re.Find([]byte(pattern))), len(re.Find([]byte(pattern)))-1)
	return len(re.Find([]byte(pattern))) - 1
}

func solve(file string) (p1, p2 int) {
	in, _ := os.ReadFile(file)
	for prog := range bytes.SplitSeq(in, []byte("\n")) {

		// p1
		wp := byte('r')
		for _, nextWp := range prog {
			p1 += tripLen(wp, nextWp)
			wp = nextWp
		}

		// p2
		wp = byte('r')
		for len(prog) > 0 {
			maxTripSize := 0
			maxTripToPos, maxTripToWP := 0, byte('0')
			for i, wpOpt := range prog {
				if tl := tripLen(wp, wpOpt); tl > maxTripSize {
					maxTripToPos, maxTripToWP, maxTripSize = i, wpOpt, tl
				}
			}
			p2 += maxTripSize
			wp, prog = maxTripToWP, slices.Concat(slices.Clone(prog[:maxTripToPos]), slices.Clone(prog[maxTripToPos+1:]))
		}
	}

	return p1, p2
}

func main() {
	start := time.Now()
	fmt.Println("Day 02: Fulminating Farmland")
	p1, p2 := solve("input.txt")
	// p1, p2 := solve("input-pub.txt")
	fmt.Println("\tPart One:", p1) // 3681
	fmt.Println("\tPart Two:", p2) // 5935
	fmt.Printf("Done in %.3f seconds \n", time.Since(start).Seconds())
}
