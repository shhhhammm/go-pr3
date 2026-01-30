package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	str := scanner.Text()
	nums := strings.Split(str, ";")
	r := make([]string, 2)
	for i, j := range nums {
		for _, p := range strings.ReplaceAll(j, ",", ".") {
			if p != ' ' {
				r[i] += string(p)
			}
		}
	}

	a, err := strconv.ParseFloat(r[0], 64)
	if err != nil {
		fmt.Println("error in num 1")
		return
	}

	b, err := strconv.ParseFloat(r[1], 64)
	if err != nil {
		fmt.Println("error in num 2")
		return
	}

	fmt.Printf("%.4f", a/b)

}
