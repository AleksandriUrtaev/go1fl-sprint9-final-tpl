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
	sl := make([]int, size)

	for i := range sl {
		sl[i] = rand.Int()
	}
	return sl

}

// maximum returns the maximum number of elements.

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max

}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	if len(data) == 0 {
		return 0
	}

	if CHUNKS <= 0 || len(data) <= CHUNKS {
		return maximum(data)
	}

	chSize := len(data) / CHUNKS

	mVals := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chSize
		end := start + chSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		chunk := data[start:end]

		wg.Add(1)
		go func(idx int, c []int) {
			defer wg.Done()
			mVals[idx] = maximum(c)
		}(i, chunk)
	}

	wg.Wait()

	return maximum(mVals)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	mTime := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, mTime)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	mTime = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, mTime)
}
