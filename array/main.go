package main

import (
	"fmt"
)


func main() {
	vals := []int{1, 15, 6, 7}

	result := sumUp(1, vals...)

	fmt.Println(result)
}


func factorial(n int) int {
	if n == 0 {
		return 1
	}
	a := factorial(n-1)
	fmt.Println(n, " * ", a, ", ", "n - 1 == ", n-1)
	return n * a
}

func sumUp(first int, numbers ...int) int {
	vals := 0
	for _, val := range numbers {
		vals += val
	}

	return vals + first
}