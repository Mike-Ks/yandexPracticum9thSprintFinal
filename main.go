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

	// checkig if size is correct
	if size <= 0 {
		//fmt.Println("incorrect size")
		return nil
	}

	// create slice for "size" elements
	slice := make([]int, size)

	// cycle where slice is filled with rnd numbers
	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)

	for i := range slice {
		slice[i] = r.Intn(999_999_999)
	}

	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	//check for empty slice
	if len(data) == 0 {
		//fmt.Println("slice is empty")
		return 0
	}

	//check for one-element slice
	if len(data) == 1 {
		//fmt.Println("one-element slice")
		return data[0] //choice wasn't too hard
	}

	//consecutive search for biggest element in slice
	tempMax := data[0]
	for _, v := range data {
		if v > tempMax {
			tempMax = v
		}
	}
	return tempMax
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup

	//check for empty slice
	if len(data) == 0 {
		return 0
	}

	//main fork
	//if input slice is very small, it is processed synchronously
	//if input slice is big enough, it is processed asynchronously with goroutines

	if len(data) < CHUNKS {
		return maximum(data)
	}

	//split slice into smaller slices
	chunkSize := len(data) / CHUNKS

	//creating intermediate storage for local max values
	maxValues := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}

		//starting goroutine for processing this part of slice
		wg.Add(1)

		go func(sub []int, idx int) {
			defer wg.Done()
			//check for empty slice
			if len(sub) == 0 {
				return
			}

			//check for one-element slice
			if len(sub) == 1 {
				//fmt.Println("one-element slice")
				maxValues[idx] = sub[0]
				return
			}

			//consecutive search for biggest element in slice
			tempMax := sub[0]
			for _, v := range sub[1:] {
				if v > tempMax {
					tempMax = v
				}
			}
			maxValues[idx] = tempMax

		}(data[start:end], i)
	}
	wg.Wait()

	return maximum(maxValues)
}

func main() {

	//generate slice
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	//synchronous search
	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed)

	//asynchronous search
	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed)
}
