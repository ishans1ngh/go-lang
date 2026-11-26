package main

import "fmt"

func main() {
	const name = "golang"

	// name = "python" // This will cause a compile error
	fmt.Println(name)

	const (
		class   = 12
		section = "A"
	)

	fmt.Println(class)
	fmt.Println(section)
}
