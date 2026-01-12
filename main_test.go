package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Maximum
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"duplicates", []int{4, 5, 1, 6, 1}, 6},
		{"all equal", []int{55, 55, 55}, 55},
		{"normal", []int{2, 3, 4, 5, 6}, 6},
		{"max at start", []int{5, 4, 3, 2, 1}, 5},
		{"single element", []int{21}, 21},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, maximum(tt.input))
		})
	}
}

// maxChunks
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single element", []int{17}, 17},
		{"all equal", []int{55, 55, 55}, 55},
		{"duplicates", []int{4, 7, 6, 7, 2}, 7},
		{"max at start", []int{12, 7, 5, 3, 1}, 12},
		{"normal", []int{2, 4, 6, 8, 12}, 12},
		{"slice size 6", []int{3, 6, 9, 12, 15, 18}, 18},
		{"slice size 5", []int{1, 3, 5, 7, 9}, 9},
		{"large slice", func() []int {
			large := make([]int, 900)
			for i := 0; i < 900; i++ {
				large[i] = i + 1
			}
			return large
		}(), 900},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			assert.Equal(t, tt.expected, maxChunks(tt.input))

		})
	}
}

// generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"size 0", 0},
		{"size 1", 1},
		{"size 50", 50},
		{"size neg", -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			result := generateRandomElements(tt.size)

			if tt.size <= 0 {

				assert.Nil(t, result)

			} else {
				assert.Len(t, result, tt.size)
				for _, v := range result {

					assert.Greater(t, v, 0)

				}
			}
		})
	}
}
