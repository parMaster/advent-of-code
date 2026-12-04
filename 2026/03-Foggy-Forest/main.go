package main

import (
	"advent-of-code/2026/utils"
	"fmt"
	"image"
	"os"
	"strings"
	"time"
)

type Grid struct {
	utils.Grid
	bounds image.Rectangle
}

func (g Grid) squaresFrom(lt image.Point) (res int) {
	for i := range g.bounds.Max.X - max(lt.X, lt.Y) {
		if i == 0 {
			continue
		}

		if true &&
			g.Grid[lt] == '#' &&
			g.Grid[lt.Add(image.Point{i, 0})] == '#' &&
			g.Grid[lt.Add(image.Point{0, i})] == '#' &&
			g.Grid[lt.Add(image.Point{i, i})] == '#' {

			res++
		}
	}

	return
}

type square struct {
	a, b, c, d image.Point
}

// lexicographical A less than B
func lt(a, b image.Point) bool {
	if a.X != b.X {
		return a.X < b.X
	}
	return a.Y < b.Y
}

func solve(file string) (p1, p2 int) {
	in, _ := os.ReadFile(file)
	inGrid, bounds := ReadGrid(string(in))
	var g Grid = Grid{inGrid, bounds}

	// p1
	for pt := range g.Grid {
		p1 += g.squaresFrom(pt)
	}

	// p2
	squares := []square{}
	for a := range g.Grid {
		for b := range g.Grid {
			if a.Eq(b) {
				continue
			}

			dx, dy := b.X-a.X, b.Y-a.Y

			c := image.Pt(b.X-dy, b.Y+dx)
			d := image.Pt(a.X-dy, a.Y+dx)

			if g.Grid[c] == '#' && g.Grid[d] == '#' &&
				lt(a, b) &&
				lt(a, c) &&
				lt(a, d) {
				squares = append(squares, square{a, b, c, d})
			}
		}
	}

	p2 = len(squares)

	g.Render(image.Point{-1, -1}, bounds, map[rune]string{'.': "empty", 'x': "half", '#': "full"})
	return
}

func main() {
	start := time.Now()
	fmt.Println("Day 03: Foggy Forest")
	p1, p2 := solve("input.txt")
	// p1, p2 := solve("input-pub-2.txt")
	fmt.Println("\tPart One:", p1) // 331
	fmt.Println("\tPart Two:", p2) // 1369 high
	fmt.Printf("Done in %.3f seconds \n", time.Since(start).Seconds())
}

func ReadGrid(in string) (g utils.Grid, bounds image.Rectangle) {
	g = make(map[image.Point]rune)
	var w, h int
	for y, l := range strings.Split(strings.TrimSpace(string(in)), "\n") {
		w = len(l)
		h = y + 1
		for x, r := range strings.TrimSpace(l) {
			if r == '#' {
				g[image.Point{x, y}] = r
			}
		}
	}
	bounds = image.Rect(0, 0, w, h)
	return
}
