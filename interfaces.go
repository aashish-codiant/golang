package main

import "fmt"

// Without interfaces, we can define the behavior of different payment methods using structs and methods. In this example, we have two payment methods: Cash and Card. Each struct has a Pay method that implements the payment behavior.
// type Cash struct{}

// func (c Cash) Pay() {
// 	fmt.Println("Paying with cash")
// }

// type Card struct{}

// func (c Card) Pay() {
// 	fmt.Println("Paying with card")
// }

// With interfaces, we can define a common behavior for different payment methods. In this example, we define a PaymentMethod interface that has a Pay method. Both Cash and Card structs implement the PaymentMethod interface by providing their own implementation of the Pay method.
type PaymentMethod interface {
	Pay()
}

type Cash struct{}

func (c Cash) Pay() {
	fmt.Println("Paying with cash")
}

type CreditCard struct{}

func (c CreditCard) Pay() {
	fmt.Println("Paying with credit card")
}

type DebitCard struct{}

func (d DebitCard) Pay() {
	fmt.Println("Paying with debit card")
}

func ProcessPayment(p PaymentMethod) {
	p.Pay()
}

type Animal interface {
	Sound()
	Eat() string
	Weight() float64
}

func (d Dog) Eat() string {
	return "Dog is eating"
}

type Dog struct{}

func (d Dog) Sound() {
	fmt.Println("Woof!")
}

type Cat struct{}

func (c Cat) Sound() {
	fmt.Println("Meow!")
}

type Lion struct{}

func (l Lion) Sound() {
	fmt.Println("Roar!")
}

func MakeSound(a Animal) {
	a.Sound()
}

func CanEat(a Animal) {
	a.Eat()
}

func main() {
	// fmt.Println("Hello World")
	// card := Card{}
	// cash := Cash{}

	// cash.Pay()
	// card.Pay()
	// ------------------------------------

	cash := Cash{}
	creditCard := CreditCard{}
	debitCard := DebitCard{}

	ProcessPayment(cash)
	ProcessPayment(creditCard)
	ProcessPayment(debitCard)

	fmt.Println("Animal Sounds:")
	dog := Dog{}
	cat := Cat{}
	lion := Lion{}

	MakeSound(dog.Eat("bite"))
	MakeSound(cat.Eat("fish"))
	MakeSound(lion)

}
