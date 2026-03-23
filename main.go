package main

import (
	"fmt"
)

func main() {
	var helloString string = "Hello World"
	fmt.Println(helloString)

	intExample := int32(128)
	fmt.Println(intExample)

	// Неявная типизация нескольких переменных.
	firstName, lastName := "Vladimir", "Martynenko"
	fmt.Println(firstName, lastName)
}
