package main

import (
	"fmt"
	"os"
)

func main() {
	// go run main.go foo bar
	fmt.Printf("%#v\n", os.Args)

	println("path: ", os.Args[0])
	println("first argument: ", os.Args[1])
	println("second argument: ", os.Args[2])
}
