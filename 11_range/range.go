package main

import "fmt"

// range is used for iterating over data structure
func main() {

	nums := []int{1, 2, 4, 5, 6}

	// for i := 0; i < len(nums); i++ {
	// 	fmt.Println(nums[i])
	// }

	//Using range to iterate array
	for i, num := range nums {
		fmt.Println(i, num)
	}

	//using range to iterarte map
	m := map[string]int{"Price": 30, "age": 5}
	fmt.Println("Iterating over a map")
	for k, v := range m {
		fmt.Println("key: ", k)
		fmt.Println("Value: ", v)
	}

	//Iterating a String
	s := "goLang"
	// a --> Index
	// b --> Unicode Value
	for a, b := range s {
		fmt.Println(a, b, string(b))
	}

}
