// Tjark Janke 260ADM037
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import(
	"math"
	"sync"
	"strings"
	"fmt"
	"strconv"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Tjark"
	StudentSurname = "Janke"
	StudentID      = "260ADM037"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.


// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	chunkCount := int(math.Ceil(math.Sqrt(float64(n))))
	if chunkCount < 4 {
		chunkCount = 4
	}
	return chunkCount
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	length := len(nums)
	min_increase := length / k
	max_increase := length / k + 1
	largerChunks := length - (k * min_increase)
	returnSlice := make([][]int,k)

	startIndex := 0
	for i := 0; i < k; i++ {
		var increase int
		if largerChunks > 0{
			increase = max_increase
			largerChunks = largerChunks -1	
		}else {
			increase = min_increase
		}
		currSlice := make([]int, increase)
		currSlice = nums[startIndex:startIndex+increase]
		returnSlice[i] = currSlice
		startIndex += increase

	}


	
	return returnSlice
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	returnSlice := make([]int,0, len(a) + len(b))
	a_index,b_index := 0,0
	for true{
		if!(a_index < len(a)){
			returnSlice = append(returnSlice, b[b_index:len(b)]...)
			break
		}
		if!(b_index < len(b)){
			returnSlice = append(returnSlice, a[a_index:len(a)]...)
			break
		}
		
		if a[a_index] < b[b_index]{
			returnSlice = append(returnSlice,a[a_index])
			a_index += 1
		}else{
			returnSlice = append(returnSlice,b[b_index])
			b_index += 1
		}

	}
	return returnSlice
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	length := len(chunks)
	if length == 0 {
		return nil
	}else if length == 1{
    	dst := make([]int, len(chunks[0]))
		copy(dst, chunks[0])
		return dst
	}else{
		middle := length / 2
		left := MergeAll(chunks[0:middle])
		right := MergeAll(chunks[middle:length])
		return MergeTwo(left, right)
	}
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)              // one more goroutine to wait for (before starting it!)
		go func(chunk []int) {
			defer wg.Done()    // this goroutine is finished
			sortFn(chunk)
		}(chunk)
	}
	wg.Wait()                  // blocks until every Done() has happened
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	dst := make([]int, len(nums))
	copy(dst, nums)
	
	count := ChunkCount(len(dst))
	chunks := SplitChunks(dst, count)
	SortChunks(chunks,SortChunk)
	merged := MergeAll(chunks)
	return merged
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	returnSlice := make([]int,0)

	for index, line := range lines {
		lineTrimmed := strings.TrimSpace(line)
		if lineTrimmed == ""{
			continue
		}
		num, err := strconv.Atoi(lineTrimmed)
		if err != nil{
			return nil, fmt.Errorf("line %d: ...", index + 1)
		}
		returnSlice = append(returnSlice, num)

	}
	return returnSlice,nil
}
