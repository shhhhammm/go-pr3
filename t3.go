package main

import (
	"fmt"
	"strconv"
	"unicode"
)

func adding(a string, b string) int {
	var x, y int
	for _, j := range a {
		if unicode.IsDigit(j) {
			x *= 10
			t, _ := strconv.Atoi(string(j))
			x += t
		}
	}

	for _, j := range b {
		if unicode.IsDigit(j) {
			y *= 10
			t, _ := strconv.Atoi(string(j))
			y += t
		}
	}

	return x + y
}

func main() {
	var a, b string
	fmt.Scan(&a, &b)
	fmt.Println(adding(a, b))
}
