package main

import "fmt"

// simple function
func add(a int, b int) (int, int, int) {
	return a + b, a * b, a - b
}

func main() {

	add, mul, sub := add(7, 6)
	fmt.Println(add, mul, sub)

}
