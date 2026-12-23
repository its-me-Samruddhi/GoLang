package main

import "fmt"

func main() {
	balance := 10000
	var amount int
	var choice int

	fmt.Println("===Welcome to ATM===")
	fmt.Println("1.Check Balance")
	fmt.Println("2.Deposit Money")
	fmt.Println("3.Withdraw Money")
	fmt.Println("4.Exit")

	fmt.Print("Enter your choice:")
	fmt.Scan(&choice)

	switch choice {
	case 1:
		fmt.Println(balance)

	case 2:
		fmt.Println("Enter your amount for deposit:")
		fmt.Scan(&amount)
		if amount > 0 {
			balance = balance + amount
			fmt.Println("Total balance =", balance)
		} else {
			fmt.Println("Invalid deposit amount")
		}

	case 3:
		fmt.Println("Enter amount for withdraw:")
		fmt.Scan(&amount)
		if amount > 0 && amount <= balance {
			balance = balance - amount
			fmt.Println("Total balance=", balance)
		} else {
			fmt.Println("Invalid amount or insufficient balance")
		}

	case 4:
		fmt.Println("GoodBye ! Have a nice day")

	default:
		fmt.Println("Invalid Choice")
	}

}
