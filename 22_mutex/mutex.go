package main

import (
	"fmt"
	"sync"
)

//mutex

type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) inc(w *sync.WaitGroup) {
	w.Done()
	p.mu.Lock()
	p.views += 1
	p.mu.Unlock()
}

func main() {

	mypost := post{views: 1}
	var wg sync.WaitGroup

	for i := 1; i < 100; i++ {

		wg.Add(1)
		go mypost.inc(&wg)

	}
	wg.Wait()
	fmt.Println(mypost.views)

}
