package main

import (
	"bufio"
	"cmp"
	_ "embed"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var defaultInput string

type idCount struct {
	id    int
	count int
}

func main() {
	inputPath := flag.String("input", "", "optional path to puzzle input file (defaults to embedded input.txt)")
	flag.Parse()

	part1, part2, err := run(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Part 1: %d\n", part1)
	fmt.Printf("Part 2: %d\n", part2)
}

func run(inputPath string) (int, int, error) {
	if inputPath == "" {
		return solve(strings.NewReader(defaultInput))
	}

	f, err := os.Open(inputPath)
	if err != nil {
		return 0, 0, fmt.Errorf("open %s: %w", inputPath, err)
	}
	defer f.Close()

	return solve(f)
}

func solve(r io.Reader) (int, int, error) {
	counts, err := parseIDCounts(r)
	if err != nil {
		return 0, 0, err
	}

	if len(counts) < 3 {
		return 0, 0, fmt.Errorf("need at least 3 unique IDs, got %d", len(counts))
	}

	entries := make([]idCount, 0, len(counts))
	for id, count := range counts {
		entries = append(entries, idCount{id: id, count: count})
	}

	// Sort by frequency descending, breaking ties by ID ascending for determinism.
	slices.SortFunc(entries, func(a, b idCount) int {
		return cmp.Or(
			cmp.Compare(b.count, a.count),
			cmp.Compare(a.id, b.id),
		)
	})

	part1 := multiplyIDs(entries[:3])
	part2 := multiplyIDs(entries[len(entries)-3:])
	return part1, part2, nil
}

func parseIDCounts(r io.Reader) (map[int]int, error) {
	counts := make(map[int]int)
	scanner := bufio.NewScanner(r)

	for lineNum := 1; scanner.Scan(); lineNum++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid ID %q: %w", lineNum, line, err)
		}
		counts[id]++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan input: %w", err)
	}

	return counts, nil
}

func multiplyIDs(entries []idCount) int {
	product := 1
	for _, e := range entries {
		product *= e.id
	}
	return product
}
