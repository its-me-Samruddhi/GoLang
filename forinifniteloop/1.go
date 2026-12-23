//Problem: Create a program that continuously accepts numbers from the user. If the user enters 0, stop the loop using break.

package main

import "fmt"

func main() {
	var num int
	for {
		fmt.Print("Enter the number:")
		fmt.Scan(&num)

		if num == 0 {
			break
		}

	}
}
