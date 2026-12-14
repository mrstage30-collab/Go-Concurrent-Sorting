// Murad Salimov 251ADB094
// Resources used: ChatGPT (OpenAI), RTU Concurrent Chunk Sorting lab instructions.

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

// ChatGPT generated the implementation and assisted with testing the seven functions.
// ChunkCount calculates ceil(sqrt(n)) with a minimum of four chunks.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	k := int(math.Sqrt(float64(n)))
	// Use integer division to correct rounding for very large integers.
	for k > n/k {
		k--
	}
	for k < n/k || (k == n/k && n%k != 0) {
		k++
	}
	return k
}

// SplitChunks copies consecutive parts of nums into separate slices.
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

// MergeTwo uses two indexes to merge without modifying either input.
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

// MergeAll merges pairs in rounds to avoid repeatedly merging a long slice.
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

// SortChunks uses the WaitGroup pattern from the lab instructions.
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
	k := ChunkCount(len(nums))
	// SplitChunks makes independent copies, so nums is not modified.
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers uses the text parsing approach from the lab instructions.
func ParseNumbers(text string) ([]int, error) {
	numbers := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, n)
	}
	return numbers, nil
}
