package main

import "fmt"

func Add(x int, y int) int { return x + y }

func Divide(x int32, y int32) (float32, int32) {
	return float32(x / y), x % y
}

func MultiplyAndDivide(x int32, y int32) (int32, float32) {
	return x * y, float32(x / y)
}

func main() {
	fmt.Println(Add(1, 2))

	resultDivide, resultMod := Divide(5, 2)
	fmt.Println(resultDivide, resultMod)

	resultMultiply, _ := MultiplyAndDivide(5, 2)
	fmt.Println(resultMultiply)
}
