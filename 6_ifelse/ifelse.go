package main

import "fmt"

func main() {
	age := 16

	// if age >= 18 {
	// 	fmt.Println("Person is an Adult")
	// } else {
	// 	fmt.Println("Person is not an Adult")
	// }

	//else if

	if age >= 18 {
		fmt.Println("Person is an Adult")
	} else if age >= 12 {
		fmt.Println("Person is an Teenager")
	} else {
		fmt.Println("Person is a child")
	}

	var role = "admin"
	var hasPermission = false

	if role == "admin" || hasPermission {
		fmt.Println("yes")
	}

	if age := 9; age >= 18 {
		fmt.Println("person is an Adult")
	} else if age >= 12 {
		fmt.Println("Person is an Teenager")
	} else {
		fmt.Println("Person is an Child")
	}
}
