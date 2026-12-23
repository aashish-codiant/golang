package main

import "fmt"

type PaymentMethod interface{}

type Cash struct{}

type CreditCard struct{}

type DebitCard struct{}

func main() {
	fmt.Println("Hello World")
}
