// Khabibullo Khudaykulov 251ADB033
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Khabibullo"
	StudentSurname = "Khudaykulov"
	StudentID      = "251ADB033"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}
	root := 0
	for root*root < n {
		root++
	}
	if root < 4 {
		return 4
	}
	return root
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		k = 1
	}
	chunks := make([][]int, k)
	base := len(nums) / k
	rem := len(nums) % k

	offset := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		part := make([]int, size)
		copy(part, nums[offset:offset+size])
		chunks[i] = part
		offset += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	current := make([][]int, len(chunks))
	for i, c := range chunks {
		cp := make([]int, len(c))
		copy(cp, c)
		current[i] = cp
	}
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}
	return current[0]
}

// AI assistant: prompt "How do I wait for multiple goroutines in Go with sync.WaitGroup without data races?" Link: <https://share.gemini.google/qoEUQJUBpKvg>
// I used sync.WaitGroup to wait until every chunk goroutine completes before returning.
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

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)
	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	nums := make([]int, 0, len(lines))
	for idx, rawLine := range lines {
		lineNum := idx + 1
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", lineNum, trimmed)
		}
		nums = append(nums, val)
	}
	return nums, nil
}
