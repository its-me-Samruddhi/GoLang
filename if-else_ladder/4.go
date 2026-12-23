// 4. Write a Go program to assign grades based on student marks.
package main

import "fmt"

func main() {
	marks := 45

	if marks >= 85 {
		fmt.Println(" A Grade")
	} else if marks >= 75 {
		fmt.Println("B Grade")
	} else if marks >= 60 {
		fmt.Println(" C Grade")
	} else if marks >= 45 {
		fmt.Println("D Grade")
	} else {
		fmt.Println("fail")
	}
}
