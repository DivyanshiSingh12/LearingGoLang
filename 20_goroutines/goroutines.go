package main

import (
	"fmt"
	"sync"
)

// Lets make a function that performs some tasks
func task(id int, w *sync.WaitGroup) {

	fmt.Println("doing task", id)
	defer w.Done()
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i <= 10; i++ {
		wg.Add(1)
		go task(i, &wg)
	}

	wg.Wait()

}
