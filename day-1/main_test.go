package main

import (
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	example := "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76"

	for _, tc := range []struct {
		name         string
		input        string
		want1, want2 int
	}{
		{"example", example, 186276, 193050},
		{"input", defaultInput, 145344468, 11290448},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p1, p2, err := solve(strings.NewReader(tc.input))
			if err != nil || p1 != tc.want1 || p2 != tc.want2 {
				t.Fatalf("got (%d, %d, %v), want (%d, %d, nil)", p1, p2, err, tc.want1, tc.want2)
			}
		})
	}
}
