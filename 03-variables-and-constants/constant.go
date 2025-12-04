package main

import "fmt"

func main() {
	const firstName string = "John"
	const lastName string = "Doe"

	const (
		country  string = "USA"
		nationID string = "12123123123"
	)

	fmt.Println(firstName)
	fmt.Println(lastName)
	fmt.Println(country)
	fmt.Println(nationID)

}
