// 5. Write a Go program to create a simple calculator using arithmetic operators. (switch)
package main

import "fmt"

func main() {
	a := 20
	b := 10
	operator := "*"

	switch operator {
	case "+":
		fmt.Println(a + b)

	case "-":
		fmt.Println(a - b)

	case "*":
		fmt.Println(a * b)

	case "/":
		fmt.Println(a / b)

	default:
		fmt.Println("Invalid choice")

	}
}
