package main

import "fmt"

func sayHello() {
	fmt.Println("Hello World")
}

func sayHelloTo(name string) {
	fmt.Println("Hello " + name)
}

func main() {
	sayHello()
	sayHelloTo("John")
}
