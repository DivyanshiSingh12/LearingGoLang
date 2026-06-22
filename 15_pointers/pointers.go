package main

import "fmt"

func changeNum(num *int) {
	*num = 5
}
func hello() *int {
	i := 5
	return &i
}

func modify(arr []int) {
	//(*arr)[0] = 90
	arr[0] = 55
}

func main() {

	//PP-1 : Declaring a pointer
	// b := 225
	// var a *int = &b
	// fmt.Printf("Type of a is %T\n", a)
	// fmt.Println("address of b is", a)

	//PP-2 : Zero Value of a pointer
	// a := 25
	// var b *int
	// if b == nil {
	// 	fmt.Println("b is", b)
	// 	b = &a
	// 	fmt.Println("b is", b)
	// 	fmt.Println("Value of b is", *b)
	// }

	//PP-3 : Creating Pointers using the new function
	// size := new(int)
	// fmt.Printf("Size value is %d, type is %T, address is %v\n", *size, size, size)
	// *size = 25
	// fmt.Println("New size value is", *size)

	//PP-4 : Dereferencing a pointer
	// a := 225
	// var b *int = &a
	// fmt.Printf("The address of a %v\n", b)
	// fmt.Printf("The value of a is %d\n", *b)
	// *b++
	// fmt.Printf("The value of a is %d\n", *b)

	//PP-5 : Passing pointer to a function
	// a := 58
	// fmt.Printf("value of a before function call is %d", a)
	// b := &a
	// changeNum(b)
	// fmt.Println()
	// fmt.Printf("value of a before function call is %d", a)

	//PP-6 : Returning a pointer from a function
	// d := hello()
	// fmt.Println("Value of d", *d)

	//PP-7 : Do not pass a pointer to an array as an argument to a function. Use slice instead.

	// a := [3]int{22, 23, 24}
	// modify(&a)
	// fmt.Println(a)

	//But we should use slices instead for these

	a := [3]int{88, 89, 90}
	modify(a[:])
	fmt.Println(a)

}
