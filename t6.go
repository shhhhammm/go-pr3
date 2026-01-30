package main

import (
	"fmt"
	"strings"
)

type Battery struct {
	full int
}

func (bat Battery) String() string {
	empty := 10 - int(bat.full)
	return "[" + strings.Repeat(" ", empty) + strings.Repeat("X", bat.full) + "]"
}

func main() {
	var input string

	fmt.Scan(&input)

	var count int
	for _, j := range input {
		if j == '1' {
			count++
		}
	}

	bat := Battery{full: count}

	fmt.Println(bat)
}
