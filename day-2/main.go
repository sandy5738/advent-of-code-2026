package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
)

//go:embed input.txt
var puzzleInput string

var colorMap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func solve(input string) (int, error) {

	sanitized := strings.TrimSpace(input)
	cur := 0
	total := 0

	for _, ch := range sanitized {
		next, ok := colorMap[ch]
		if !ok {
			return 0, fmt.Errorf("unknown color %q", ch)
		}
		dist := next - cur
		if dist <= 0 {
			dist += 6
		}
		cur = next
		total += dist
	}
	return total, nil
}

func solveTwo(input string) (int, error) {
	sanitized := strings.TrimSpace(input)
	cur := 0
	total := 0
	var counts [6]int
	for _, ch := range sanitized {
	idx, ok := colorMap[ch]
	if !ok {
		return 0, fmt.Errorf("unknown color %q", ch)
	}
	counts[idx]++


}
 for range len(sanitized) {for dist := 6; dist >= 1; dist-- {
		next := (cur + dist) %6
		if counts[next] > 0 {
			counts[next]--
			total += dist
					cur = next
					break
		}

	}}
return total, nil
}

func main() {

	ans, err := solve(puzzleInput)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	ans2, err := solveTwo(puzzleInput)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("part 1:", ans)
	fmt.Println("part 2:", ans2)
}
