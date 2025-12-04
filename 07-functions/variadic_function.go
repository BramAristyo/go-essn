package main

import "fmt"

func sumAll(numbers ...int) int {
	sum := 0
	for _, n := range numbers {
		sum += n
	}

	return sum
}

func main() {
	fmt.Println("Result :", sumAll(1, 2, 3))

	numbers := []int{1, 2, 3}
	sum := sumAll(numbers...)
	fmt.Println(sum)
}
