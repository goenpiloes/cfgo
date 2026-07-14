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

func solve(slen int, s string) int {
	// fmt.Println(slen)
	// fmt.Println(s)
	max := 0
	count := 0
	runes := []rune(s)
	for i := range slen {
		if runes[i] == '#' {
			count++
		} else { // s[i] == "*"
			count = 0
		}
		if count > max {
			max = count
			// fmt.Printf("%d\n", max)
		}
	}

	return max/2 + max%2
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
		s := sc.Next()

		result := solve(n, s)
		fmt.Fprintf(out, "%d\n", result)

	}
}
