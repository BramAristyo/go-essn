package main

import "fmt"

func main() {
	add := func(a, b int) int {
		return a + b
	}

	res := add(5, 3)
	fmt.Println(res)

	calculate := func(operation func(int, int) int, x, y int) int {
		return operation(x, y)
	}

	subtract := func(a, b int) int {
		return a - b
	}

	multiply := func(a, b int) int {
		return a * b
	}

	fmt.Println("10 - 2 =", calculate(subtract, 10, 2))
	fmt.Println("10 * 2 =", calculate(multiply, 10, 2))
}
