package main

import (
	"fmt"
	"sync"
)

func f1(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 500; i++ {
		fmt.Println("KI")
	}
}

func f2(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 500; i++ {
		fmt.Println("32")
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	go f1(&wg)
	go f2(&wg)

	wg.Wait()
}
