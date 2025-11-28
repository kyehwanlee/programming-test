package main

import (
	"fmt"
	"math/rand"
)

func random100() int {
	return rand.Intn(100)
}

func main() {
	rand := func() interface{} {
		return rand.Intn(100)
	}
	fmt.Printf("vim-go: %d\n", rand())
	fmt.Printf("test: %v\n", random100())
}
