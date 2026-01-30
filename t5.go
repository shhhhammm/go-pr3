package main

import (
	"fmt"
	"strconv"
)

func main() {

	fn := func(x uint) uint {
		s := strconv.Itoa(int(x))
		var res uint
		for _, j := range s {
			if j%2 == 0 && j != '0' {
				res *= 10
				t, _ := strconv.Atoi(string(j))
				res += uint(t)
			}
		}
		if res == 0 {
			return 100
		}
		return res
	}

	fmt.Println(fn(727178))
}
