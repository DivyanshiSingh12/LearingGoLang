package main

import (
	"fmt"
)

func main() {
	//simple switch
	//

	//multiple condition switch

	// switch time.Now().Weekday(){

	// case time.Saturday, time.Sunday:
	// 	fmt.Println("Its a weekend")
	// default:
	// 	fmt.Println("Its work day")

	// }

	//type switch
	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println("its a integer")
		case string:
			fmt.Println("its a string")
		case bool:
			fmt.Println("its a bool")
		default:
			fmt.Println("other", t)
		}
	}

	whoAmI(99.8)

}
