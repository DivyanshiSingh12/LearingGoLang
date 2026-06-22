package main

import "fmt"

// generics
// func printSlice[T any](items []T) if we want to use any data type
func printSlice[T string | int | bool](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

//LIFO

type Stack[T comparable] struct {
	element []T
}

func main() {
	//names := []string{"golang", "typescript"}
	nums := []int{1, 2, 3}

	printSlice(nums)

	// myStack := Stack[string]{

	// 	element: []string{"goLang", "python"},
	// }
	// fmt.Println(myStack)

}
