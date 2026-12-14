// Murad Salimov 251ADB094
// Resources used: RTU lab instructions, ChatGPT (initial implementation assistance).
// The initial implementation was later modified by me.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Murad"
	StudentSurname = "Salimov"
	StudentID      = "251ADB094"
)

func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return [][]int{}
	}

	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}

		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:start+size])
		start += size
	}

	return chunks
}

func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)

		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i])
			}
		}

		chunks = next
	}

	return append([]int{}, chunks[0]...)
}

func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

func ConcurrentSort(nums []int) []int {
	chunks := SplitChunks(nums, ChunkCount(len(nums)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

func ParseNumbers(text string) ([]int, error) {
	numbers := []int{}

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q",
				i+1,
				line,
			)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
