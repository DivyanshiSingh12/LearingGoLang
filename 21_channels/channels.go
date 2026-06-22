package main

import (
	"fmt"
)

//Use channel in place of wait group also
//use wait group for multiple value processing

// func processNum(numChan chan int) {
// 	fmt.Println("The channel is running")
// 	numChan <- 5
// 	fmt.Println("Put the number in Channel")
// 	time.Sleep(time.Second)

// }

func task(boolChan chan bool) {
	defer func() { boolChan <- true }()
	fmt.Println("processing.....")
}

func main() {

	boolChan := make(chan bool)
	go task(boolChan)

	<-boolChan

	// numChan := make(chan int)

	// go processNum(numChan)

	// message := <-numChan
	// fmt.Println(message)

}
