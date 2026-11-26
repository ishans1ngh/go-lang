package main

import "fmt"

func main() {
	// auto type inference
	var name = "golang"
	fmt.Println(name)

	// explicit type
	var age int = 25
	fmt.Println(age)

	// short variable declaration
	weight := 70
	fmt.Println(weight)
}
