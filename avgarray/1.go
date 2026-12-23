// fine the avg of all elemts of array
package main

import "fmt"

func main() {
	arr := [3]int{10, 20, 30}
	var avg int
	var sum int

	for i := 0; i < 3; i++ {
		sum += arr[i]
		avg = sum / (len(arr))
	}
	fmt.Println("average of array elements:", avg)

}
