package main

import (
	"fmt"
	"maps"
)

// maps -> hash, objects, dict
func main() {
	// creating map

	// m := make(map[string]string)

	// //setting an element
	// m["name"] = "golang"

	//get an element
	// fmt.Println(m["name"])

	// m["area"] = "backend"

	// fmt.Println(m["area"])
	// delete(m, "area")
	// fmt.Println(len(m))

	// clear(m)
	// fmt.Println(m)

	// m := map[string]int{"price": 200, "phone": 3, "area": 15}
	// fmt.Println(m)

	// k, ok := m["price"]
	// fmt.Println(k)
	// if ok {
	// 	fmt.Println("all ok")
	// } else {
	// 	fmt.Println("not ok")
	// }

	m1 := map[string]int{"price": 310, "age": 5}
	m2 := map[string]int{"price": 30, "age": 5.0}
	fmt.Println(maps.Equal(m1, m2))

}
