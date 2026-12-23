package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(100)
	if len(data) != 100 {
		t.Fatalf("got %d elements, want 100", len(data))
	}
	for _, value := range data {
		if value <= 0 || value > SIZE {
			t.Fatalf("value out of range: %d", value)
		}
	}
	for _, size := range []int{0, -1} {
		if got := generateRandomElements(size); len(got) != 0 {
			t.Fatalf("size %d: got %d elements, want 0", size, len(got))
		}
	}
}

func TestMaximum(t *testing.T) {
	cases := []struct {
		name string
		data []int
		want int
	}{
		{"normal", []int{1, 7, 3}, 7},
		{"negative", []int{-5, -2, -9}, -2},
		{"one element", []int{42}, 42},
		{"empty", nil, 0},
		{"uneven chunks", []int{1, 2, 3, 4, 5, 6, 7, 8, 100}, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maximum(tc.data); got != tc.want {
				t.Fatalf("maximum: got %d, want %d", got, tc.want)
			}
			if got := maxChunks(tc.data); got != tc.want {
				t.Fatalf("maxChunks: got %d, want %d", got, tc.want)
			}
		})
	}
}
