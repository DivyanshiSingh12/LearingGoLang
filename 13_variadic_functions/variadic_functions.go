package main

import "fmt"

// unlimmited parameter
func sum(nums ...int) int {
	//we get a slice of nums
	total := 0

	for _, num := range nums {

		total = total + num

	}

	return total

}

func main() {
	fmt.Println(1, 2, 3, 4, 5, "hello")
	nums := []int{2, 3, 4, 5, 6, 7}
	a := sum(nums...)
	fmt.Println(a)
}
