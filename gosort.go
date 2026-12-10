// Tjark Janke 260ADM037
// Resources used: Claude (Anthropic, via Claude Code; used as a tutor for hints only, no solution code) Link: https://github.com/Tjark-RTU/Graded-Lab-3/blob/main/ai-transcript.md; A Tour of Go (go.dev/tour); Go package docs (pkg.go.dev: math, sync, strings, strconv, fmt, builtin); The Go Programming Language Specification (go.dev/ref/spec); Effective Go (go.dev/doc/effective_go); Go blog "Fixing For Loops in Go 1.22" (go.dev/blog/loopvar-preview); Wikipedia "Merge sort"
// Note on the AI link: Claude Code does not offer sharing a chat via a link, so the session was
// exported and committed as ai-transcript.md (my questions and Claude's answers); the raw export is available on request.

package main

import (
        "fmt"
        "math"
        "strconv"
        "strings"
        "sync"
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
	// AI (Claude): prompts "Where is the syntax error in this code" and
	//   "Give me some more direct pointers ... Should I use int64?" Link: https://github.com/Tjark-RTU/Graded-Lab-3/blob/main/ai-transcript.md
	//   Claude pointed me to the Tour (variable declarations, exported names,
	//   type conversions) and pkg.go.dev/math. The fixed code is my own.
        chunkCount := int(math.Ceil(math.Sqrt(float64(n))))
        if chunkCount < 4 {
                chunkCount = 4
        }
        return chunkCount
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// AI (Claude): prompts "help me with SplitChunks next", "Why is it 3,3,2,2
	//   and not 3,3,3,1?", "How do I create the array of slices?" and "Where is
	//   the syntax error in this function" Link: https://github.com/Tjark-RTU/Graded-Lab-3/blob/main/ai-transcript.md
	//   Claude asked guiding questions (equal share, leftovers, who gets the
	//   extras), explained the "else on the same line" rule and block scope, and
	//   pointed me to make() and slice expressions in the Tour. The code is my own.
        length := len(nums)
        minIncrease := length / k
        maxIncrease := length/k + 1
        largerChunks := length % k
        returnSlice := make([][]int, k)

        startIndex := 0
        for i := 0; i < k; i++ {
                var increase int
                if largerChunks > 0 {
                        increase = maxIncrease
                        largerChunks = largerChunks - 1
                } else {
                        increase = minIncrease
                }
                currSlice := nums[startIndex : startIndex+increase]
                returnSlice[i] = currSlice
                startIndex += increase

        }

        return returnSlice
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// AI (Claude): prompt "Why does this append not work?" Link: https://github.com/Tjark-RTU/Graded-Lab-3/blob/main/ai-transcript.md
	//   Claude explained the ... syntax for appending a slice and that append
	//   adds after the current length (so make with length 0 and a capacity).
	//   The code is my own.
        returnSlice := make([]int, 0, len(a)+len(b))
        aIndex, bIndex := 0, 0
        for {
                if !(aIndex < len(a)) {
                        returnSlice = append(returnSlice, b[bIndex:]...)
                        break
                }
                if !(bIndex < len(b)) {
                        returnSlice = append(returnSlice, a[aIndex:]...)
                        break
                }

                if a[aIndex] < b[bIndex] {
                        returnSlice = append(returnSlice, a[aIndex])
                        aIndex += 1
                } else {
                        returnSlice = append(returnSlice, b[bIndex])
                        bIndex += 1
                }

        }
        return returnSlice
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// AI (Claude): prompts "Is there a way to write MergeAll cleanly using
	//   recursion?" and "Please write the cases out in a bit more detail"
	//   Link: https://github.com/Tjark-RTU/Graded-Lab-3/blob/main/ai-transcript.md
	//   I used the divide-and-conquer idea (base cases for 0 and 1 chunk, split
	//   the chunk list in half, MergeTwo the results); see also Wikipedia
	//   "Merge sort". The code is my own.
        length := len(chunks)
        if length == 0 {
                return nil
        } else if length == 1 {
                dst := make([]int, len(chunks[0]))
                copy(dst, chunks[0])
                return dst
        } else {
                middle := length / 2
                left := MergeAll(chunks[:middle])
                right := MergeAll(chunks[middle:])
                return MergeTwo(left, right)
        }
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// The WaitGroup pattern (and its comments below) is adapted from the
	// example in section 6 of the assignment; docs: pkg.go.dev/sync#WaitGroup.
	// AI (Claude): prompt "help me with SortChunks next" Link: https://github.com/Tjark-RTU/Graded-Lab-3/blob/main/ai-transcript.md
	//   Claude explained how to map the example onto chunks, why Add comes
	//   before go, and why there is no data race. The code is my own.
        var wg sync.WaitGroup
        for _, chunk := range chunks {
                wg.Add(1) // one more goroutine to wait for (before starting it!)
                go func(chunk []int) {
                        defer wg.Done() // this goroutine is finished
                        sortFn(chunk)
                }(chunk)
        }
        wg.Wait() // blocks until every Done() has happened
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// AI (Claude): prompts "Where does sortFn come from in ConcurrentSort?",
	//   "How do I import it" and "How do I create a copy of a [][]int"
	//   Link: https://github.com/Tjark-RTU/Graded-Lab-3/blob/main/ai-transcript.md
	//   Claude explained function values, that files in the same package need
	//   no import, and that nums should be copied with copy() before splitting.
	//   The code is my own.
        dst := make([]int, len(nums))
        copy(dst, nums)

        count := ChunkCount(len(dst))
        chunks := SplitChunks(dst, count)
        SortChunks(chunks, SortChunk)
        merged := MergeAll(chunks)
        return merged
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// AI (Claude): prompts "How do I split \n in go", "Why doesnt this work?
	//   num, err = strconv.Atoi(lineTrimmed)" and "Is there anything wrong with
	//   this code?" Link: https://github.com/Tjark-RTU/Graded-Lab-3/blob/main/ai-transcript.md
	//   Claude pointed me to strings.Split/TrimSpace, explained = vs :=, and
	//   pointed out blank lines, the 0-based index and the error format.
	//   The code is my own.
        lines := strings.Split(text, "\n")
        returnSlice := make([]int, 0)

        for index, line := range lines {
                lineTrimmed := strings.TrimSpace(line)
                if lineTrimmed == "" {
                        continue
                }
                num, err := strconv.Atoi(lineTrimmed)
                if err != nil {
                        return nil, fmt.Errorf("line %d: invalid integer: \"%s\"", index+1, lineTrimmed)
                }
                returnSlice = append(returnSlice, num)

        }
        return returnSlice, nil
}