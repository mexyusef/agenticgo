//go:build !llmkitgo
// +build !llmkitgo

package main

import "fmt"

func main() {
	fmt.Println("Enable the llmkitgo build tag to run this example.")
	fmt.Println("Example: go run -tags llmkitgo ./examples/llmkitgo-adapter")
}
