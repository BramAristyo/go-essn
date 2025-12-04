package main

import "fmt"

func main() {
	type Age int
	var MyAge Age = 30

	fmt.Println("My age is", MyAge)
}
