package main

import (
	"maps"
	"testing"
)

func TestCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want map[string]int
	}{
		{"empty", "", map[string]int{}},
		{"case-punct", "Hello, hello world!", map[string]int{
			"hello": 2,
			"world": 1,
		}},
		{"hyphen", "aa aa- -aa -aa- --aa-- a-a a_a _a a_ aa' a'a", map[string]int{
			"aa":  6,
			"a-a": 1,
			"a_a": 1,
			"_a":  1,
			"a_":  1,
			"a'a": 1,
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := count(tc.in)
			if !maps.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
