package main

import (
	"errors"
)

func convert(x int64) (uint16, error) {
	if x < 0 || x > 65536 {
		return 0, errors.New("x not in uint16 range")
	}
	return uint16(x), nil
}
