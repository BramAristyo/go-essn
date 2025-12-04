package main

import "fmt"

func getDataUser() (email, username, name string) {
	email = "johndoe@example.com"
	username = "John21"
	name = "John Doe"

	return email, username, name
}

func main() {
	e, u, n := getDataUser()
	fmt.Println(e, u, n)
}
