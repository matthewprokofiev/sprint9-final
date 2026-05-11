package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	result := make([]int, size)
	for i := range size {
		result[i] = rand.Int()
	}
	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	maxInt := data[0]
	for _, v := range data[1:] {
		if v > maxInt {
			maxInt = v
		}
	}
	return maxInt
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup
	maxIntSlice := make([]int, CHUNKS)
	sliceSize := len(data) / CHUNKS

	for i := range CHUNKS {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			start := i * sliceSize
			end := start + sliceSize
			if i == CHUNKS-1 {
				end = len(data)
			}
			maxInt := maximum(data[start:end])
			maxIntSlice[i] = maxInt
		}(i)
	}
	wg.Wait()

	maxInt := maximum(maxIntSlice)
	return maxInt
}

func main() {
	var elapsed int64

	fmt.Printf("Генерируем %d целых чисел \n", SIZE)
	start1 := time.Now()
	RandomElementsList := generateRandomElements(SIZE)
	end1 := time.Now()

	elapsed = end1.Sub(start1).Microseconds()
	if RandomElementsList != nil {
		fmt.Printf("Время затраченное на генерацию чисел: %d μs\n", elapsed)
	}

	fmt.Println("Ищем максимальное значение в один поток")
	start2 := time.Now()
	max := maximum(RandomElementsList)
	end2 := time.Now()

	elapsed = end2.Sub(start2).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d μs\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start3 := time.Now()
	maxChunks(RandomElementsList)
	end3 := time.Now()

	elapsed = end3.Sub(start3).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d μs\n", max, elapsed)
}
