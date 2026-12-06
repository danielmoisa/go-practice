package main

import (
	"fmt"
	"strings"
	"sync"
)

// Before Go 1.25+
// func main() {
// 	var wg sync.WaitGroup
// 	var mu sync.Mutex
// 	total := 0
// 	for i := 1; i <= 100; i++ {
// 		wg.Add(1)
// 		go func() {
// 			defer wg.Done()
// 			mu.Lock()
// 			total += i
// 			mu.Unlock()
// 		}()
// 	}
// 	wg.Wait()
// 	fmt.Println(total)
// }

func main() {
	results := make([]string, 3)
	var wg sync.WaitGroup

	for i, name := range []string{"Alex", "Bob", "Ana"} {
		wg.Go(func() {
			results[i] = strings.ToUpper(name)
		})
	}

	wg.Wait()

	fmt.Println(results)
}
