package main

import "fmt"

// slice -> dynamic arrays
// most used construct in go
// + useful methods in go
func main() {
	// uninitialized slice is nil
	// var nums []int
	// //fmt.Println(nums == nil)
	// fmt.Println(len(nums))

	// var nums = make([]int, 2, 5)
	// fmt.Println(len(nums))
	// capacity -> maximum numbers of elements that can fit
	// fmt.Println(cap(nums))
	// nums = append(nums, 1)
	// nums = append(nums, 2)
	// nums = append(nums, 3)
	// nums = append(nums, 4)
	// fmt.Println(nums)
	// fmt.Println(cap(nums))

	// var nums = make([]int, 2, 5)
	// nums = append(nums, 1)
	// nums = append(nums, 2)
	// fmt.Println(cap(nums))
	// fmt.Println(len(nums))

	// nums := []int{}

	// fmt.Println(len(nums))
	// fmt.Println(cap(nums))

	// var nums = make([]int, 0, 5)
	// nums = append(nums, 2)
	// var nums1 = make([]int, len(nums))

	// fmt.Println(nums)
	// fmt.Println(nums1)
	// //copy function
	// copy(nums1, nums)

	// fmt.Println(nums1)

	// slice operator
	// var nums = []int{1, 2, 3}
	// fmt.Println(nums[1:])

	//slice operator
	// var nums1 = []int{1, 2}
	// var nums2 = []int{1, 2}
	// fmt.Println(slices.Equal(nums1, nums2))

	var nums = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(nums)

}
