package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	start := time.Now()
	var wg sync.WaitGroup
	username := fetchUser()
	respCh := make(chan any, 2)

	wg.Add(2)

	go fetchUserLikes(username, respCh, &wg)
	go fetchUserMatch(username, respCh, &wg)
	wg.Wait()
	close(respCh)

	for resp := range respCh {
		fmt.Println("resp: ", resp)
	}

	// fmt.Println("likes: ", likes)
	// fmt.Println("match: ", match)
	fmt.Println("took: ", time.Since(start))
}

func fetchUser() string {
	time.Sleep(100 * time.Millisecond)

	return "Alex"
}

func fetchUserLikes(username string, respCh chan any, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Millisecond * 150)
	respCh <- 11
}

func fetchUserMatch(username string, respCh chan any, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Millisecond * 100)

	respCh <- "Ana"
}
