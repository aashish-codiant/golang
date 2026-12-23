package main

import "fmt"

type BankAccount struct {
	AccountHolder string
	Balance       float64
}

func (b *BankAccount) Deposit(amount float64) {
	b.Balance += amount
}

func (b *BankAccount) Withdraw(amount float64) {
	if amount > b.Balance {
		fmt.Println("Insufficient funds")
		return
	} 
	
	if amount <= 0 {
		fmt.Println("Invalid amount")
		return
	} else {
		b.Balance -= amount
	}
}

func main() {

	account := BankAccount{
		AccountHolder: "John Doe",
		Balance:       5000.00,
	}
	fmt.Println("Account Holder:", account.AccountHolder)
	fmt.Println("Balance:", account.Balance)

	//add money to the account 2000.00
	account.Deposit(2000.00)
	fmt.Println("Balance after deposit:", account.Balance)
	account.Withdraw(1500.00)
	fmt.Println("Balance after withdrawal:", account.Balance)

	fmt.Println("---------------------------------------------------")
	fmt.Println("Current Account Details:", account)
	
	fmt.Println("---------------------------------------------------")
	account.Withdraw(-1000)
	fmt.Println("Current balance after -1000 withdraw:", account.Balance)
	account.Withdraw(6000.00)
	fmt.Println("Current balance after 6000 withdraw", account.Balance)
	account.Withdraw(0)
	fmt.Println("Current balance after 0 withdraw", account.Balance)

}
