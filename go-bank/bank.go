package main

import "fmt"

func main() {

	var choice float64
	var balance = 1000.0
	fmt.Println("What do you want to do?")

	for {
		fmt.Println("1. Check Balance")
		fmt.Println("2. Deposit")
		fmt.Println("3. Withdraw")
		fmt.Println("4. Exit")

		fmt.Scan(&choice)

		switch choice {
		case 1:
			fmt.Print("Your account balance is: ")
			fmt.Println(balance)
		case 2:
			var userInput float64
			fmt.Print("Enter amount: ")
			fmt.Scan(&userInput)
			balance += userInput
			fmt.Print("Your new account balance is: ")
			fmt.Println(balance)
		case 3:
			var userInput float64
			fmt.Print("Enter withdrawal amount: ")
			fmt.Scan(&userInput)
			isEnough := checkEnoughBalance(userInput, balance)
			if isEnough {
				balance -= userInput
				fmt.Print("Your new account balance is: ")
				fmt.Println(balance)
			} else {
				fmt.Print("Insufficient Balance: ")
				fmt.Println(balance)
			}
		default:
			fmt.Println("Goodbye!!")
			return
		}
	}

}

func checkEnoughBalance(amount float64, balance float64) bool {
	isEnough := balance > amount && balance-amount >= 0
	return isEnough
}
