package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// FastScanner wraps bufio.Scanner to provide fast token-based input reading.
type FastScanner struct {
	scanner *bufio.Scanner
}

// NewFastScanner creates a new FastScanner reading from standard input.
func NewFastScanner() *FastScanner {
	scanner := bufio.NewScanner(os.Stdin)
	// Allocate a large buffer (1MB) to handle very long lines of input, which is common in competitive programming.
	const maxCapacity = 1024 * 1024
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)
	// Split input by space/newline separated tokens.
	scanner.Split(bufio.ScanWords)
	return &FastScanner{scanner: scanner}
}

// Next reads the next token as a string.
func (fs *FastScanner) Next() string {
	if fs.scanner.Scan() {
		return fs.scanner.Text()
	}
	return ""
}

// NextInt reads the next token and parses it as an int.
func (fs *FastScanner) NextInt() int {
	val, _ := strconv.Atoi(fs.Next())
	return val
}

// NextInt64 reads the next token and parses it as an int64.
func (fs *FastScanner) NextInt64() int64 {
	val, _ := strconv.ParseInt(fs.Next(), 10, 64)
	return val
}

// NextFloat64 reads the next token and parses it as a float64.
func (fs *FastScanner) NextFloat64() float64 {
	val, _ := strconv.ParseFloat(fs.Next(), 64)
	return val
}

// NextIntSlice reads the next n integer tokens into a slice.
func (fs *FastScanner) NextIntSlice(n int) []int {
	res := make([]int, n)
	for i := range n {
		res[i] = fs.NextInt()
	}
	return res
}

func solve(x int, y []int) bool {
	for i := range x {
		if i == x-1 {
			if y[i] < i+1 {
				return false
			}
		} else {
			if y[i] < i+1 {
				return false
			} else {
				y[i+1] += y[i] - i - 1
			}
		}
		i++
	}
	return true
}

func main() {
	// Standard writer buffering to speed up console output
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	sc := NewFastScanner()

	// Example: Reading number of test cases
	t := sc.NextInt()

	for range t {
		// Example implementation:
		// Read size of array, then the array elements
		n := sc.NextInt()
		arr := sc.NextIntSlice(n)

		// Print using buffered writer
		// fmt.Fprintf(out, "Testcase %d: %v\n", tc+1, arr)

		if solve(n, arr) {
			fmt.Fprintf(out, "YES\n")
		} else {
			fmt.Fprintf(out, "NO\n")
		}
	}
}
