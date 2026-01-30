package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func work(x int) int {
	return x * 2
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		fmt.Println("error in scanner.Scan")
		return
	}

	line := scanner.Text()
	parts := strings.Fields(line)

	nums := map[int]int{}

	var res string = ""
	for _, j := range parts {
		num, err := strconv.Atoi(j)
		if err != nil {
			fmt.Println("error in strconv.Atoi")
			return
		}
		if _, ok := nums[num]; !ok {
			nums[num] = work(num)
		}
		res += strconv.Itoa(nums[num])
		res += " "
	}

	fmt.Println(res)

}
