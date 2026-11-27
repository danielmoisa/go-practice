package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	start := time.Now()
	var wg sync.WaitGroup

	wg.Add(2)
	go doWork(2, &wg)
	go doWork(4, &wg)

	wg.Wait()

	fmt.Printf("Work done in %v seconds \n", time.Since(start))
}

func doWork(d time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(d * time.Second)
	fmt.Println("Work done!")
}
