package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{-1, 0},
		{-1000, 0},
		{0, 0},
		{1, 1},
		{10, 10},
		{1_000_000, 1_000_000},
	}
	for _, test := range tests {
		res := generateRandomElements(test.input)
		assert.Equal(t, test.expected, len(res))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
	}{
		{[]int{1, 5, 3, 9, 2}, 9},
		{[]int{10, 5, 3, 7, 1}, 10},
		{[]int{10, 5, 1}, 10},
		{[]int{0, 0, 2, 3}, 3},
		{[]int{8}, 8},
		{[]int{}, 0},
		{[]int{5, 5, 5, 5}, 5},
	}

	for _, test := range tests {
		res := maximum(test.input)
		assert.Equal(t, test.expected, res)
	}
}

func TestMaxChunksTable(t *testing.T) {
	tests := []struct {
		size int
	}{
		{800}, // Делится ровно на 8
		{807}, // Остаток 7 элементов
		{5},   // Размер меньше количества потоков
	}

	for _, test := range tests {
		data := generateRandomElements(test.size)
		assert.Equal(t, maximum(data), maxChunks(data))

	}
}
