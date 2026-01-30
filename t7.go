package main

import (
	"bufio"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	sum := 0

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			break
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		sum += num
	}

	// Записываем результат
	writer.WriteString(strconv.Itoa(sum))
}
