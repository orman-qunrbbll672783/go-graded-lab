// Orman Gurbanli 251ADB255
// Resources used: Claude (Anthropic AI, used in Chrome), which wrote the functions, conversation link: https://claude.ai/share/a979c42f-12e1-4e15-8a28-ff482b641fd8 ; lab instructions, section 6 (WaitGroup, strings, strconv). Details in comments where used.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Orman"
	StudentSurname = "Gurbanli"
	StudentID      = "251ADB255"
)

// AI (Claude): prompt "I want you to do this graded lab so I have it open on
// this page you just follow what they say". Link: see line 2.
// Claude wrote the code of all seven functions in this file. The comment on
// each function says what the code does.

// ChunkCount returns ceil(sqrt(n)), but never less than 4.
//
// AI (Claude): same prompt as above. Counting up with integers finds the
// smallest k with k*k >= n, so there is no floating point rounding.
func ChunkCount(n int) int {
	k := 4
	for k*k < n {
		k++
	}
	return k
}

// SplitChunks splits nums into exactly k chunks in the original order. The
// first len(nums)%k chunks get one extra number. The chunks share memory with
// nums.
//
// AI (Claude): same prompt as above.
func SplitChunks(nums []int, k int) [][]int {
	size := len(nums) / k
	extra := len(nums) % k
	chunks := make([][]int, 0, k)
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks = append(chunks, nums[start:end])
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice. It does not
// change a or b.
//
// AI (Claude): same prompt as above. Two indexes, as the lab describes.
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
	// One slice is used up, so the rest of the other one is already in order.
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice. It merges
// the left half and the right half of the chunks, then merges the two results.
//
// AI (Claude): same prompt as above. Halving means each number is copied about
// log2(len(chunks)) times instead of once per chunk.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil)
	}
	mid := len(chunks) / 2
	return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
}

// SortChunks calls sortFn for every chunk, each in its own goroutine, and
// returns after all of them have finished.
//
// AI (Claude): same prompt as above. The WaitGroup pattern is the one shown in
// section 6 of the lab instructions. Each goroutine only touches its own
// chunk, so there is no data race.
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

// ConcurrentSort returns the numbers of nums in ascending order. It works on a
// copy, because the chunks share memory with the slice they are cut from.
//
// AI (Claude): same prompt as above.
func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	chunks := SplitChunks(numsCopy, ChunkCount(len(numsCopy)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line and skips blank lines. On the first
// invalid line it returns an error with the line number, counted from 1.
//
// AI (Claude): same prompt as above. The strings and strconv functions are the
// ones named in section 6 of the lab instructions.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
