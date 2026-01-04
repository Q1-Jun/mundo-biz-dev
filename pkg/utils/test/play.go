package main

import "fmt"

func main() {
	var output int = 0
	var i int
	for i = 0; i < 3; i++ {
		output *= 10
		output += 6
	}
	fmt.Println(output)
}
