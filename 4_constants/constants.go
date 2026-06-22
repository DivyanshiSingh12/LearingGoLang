package main

import "fmt"

const age = 30

var name string = "golang"

func main() {
	//const name string = "golang"
	//const age int = 30

	fmt.Println(age)
	fmt.Println(name)

	//multiple constants

	const (
		port = 5000
		host = "localhost"
	)
	fmt.Println(port, host)

}
