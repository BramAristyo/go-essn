package main

import "fmt"

type Blacklist func(string) bool

func registerUser(name string, blacklist Blacklist) {
	if blacklist(name) {
		fmt.Println("You are blocked.")
	} else {
		fmt.Println("Welcome")
	}
}

func main() {
	func(msg string) {
		fmt.Println("IIFE:", msg)
	}("Hello")

	registerUser("John", func(name string) bool {
		return name == "John"
	})
}
