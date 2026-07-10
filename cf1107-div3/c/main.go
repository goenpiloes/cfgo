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

func solve(l int, s string) int {
	count := 0
	for i := 0; i < l-1; i++ {
		if s[i] != s[i+1] {
			count++
		}
	}
	if count == 1 {
		return 2
	}

	return 1
}

func main() {
	// Standard writer buffering to speed up console output
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	sc := NewFastScanner()

	// Reading number of test cases
	t := sc.NextInt()

	for range t {
		// Reading number of characters in a string
		n := sc.NextInt()
		s := sc.Next()

		// solve the problem
		result := solve(n, s)
		fmt.Fprintf(out, "%d\n", result)
	}
}
