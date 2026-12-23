package main

import "fmt"

// func main() {

// var name = "man"
// var number = 5
// array
// var numbers [5]int
// numbers[3] =3

//dynamic array
// var a [3]int
// var b [5]int
// var numbers [5]int
// cant assign more than 3 values to static array
// numbers = []int{3, 4, 5}  cant assign dynamic array to static array
// numbers = []int{1, 3, 4, 5}  can't aasing slice to static array and also differnent length

// var numbers = [7]int{1, 2, 3, 4, 5} // dynamic array
// var numbers2 = make( []int, 3, 15) // dynamic array
// fmt.Println(len(numbers))
// fmt.Println(cap(numbers))
// fmt.Println("Slice Length ",len(numbers2))
// fmt.Println("Slice Capacity ",cap(numbers2))

// func main() {

// 	// var dev1 = "Rishabh"
// 	// var dev2 = "Aashish"

// 	// fmt.Println("Hello ", dev1, dev2)

// 	var emp = []string{"Rishabh", "Aashish", "Manoj", "Saurabh"}
// 	// make([]Type, length, capacity)

// 	fmt.Println(emp)

// }

// func main() {
// 1. Create a slice containing 5 employee salaries.
// sliceNumbers := []int{50000, 60000, 70000, 80000, 90000}

// 2. Print the original slice.
// var orgSlice = []int{10,20,30,40,50,60}

// copied := orgSlice (If we create a copy using this method then it point the values to the original array)
// copied := make([]int, len(orgSlice))

// copy(copied, orgSlice)
// copied[2] = 5555
// fmt.Println(orgSlice, copied)

// 3. Add two more salaries using append().
// var sal1 = 45000
// sal2 = 40000

// salaries := []int{500, 600,700}
// salaries = append(salaries, 900, 800, 500, 4, 2, 0) // if  we use append to add any values then it increase +1 to their existing capacity of th array

// salaries = append(salaries, 400)

// fmt.Println(salaries)

// 4. Print the length and capacity.

// fmt.Println("Length: ", len(salaries))
// fmt.Println("capacity: ", cap(salaries))
// 5. Create an independent copy using copy().
// indSalary := make ([]int, len(salaries), cap(salaries))
// copy(indSalary, salaries)
// fmt.Println("independent Salary: ", indSalary)
// copy(salaries, indSalary)
// fmt.Println("independent Salary: ", indSalary) // if i try to use copy function again then it ignore the later retain the previous values

// 6. Modify the copied slice's first element.

// indSalary[0] = 5000000

// 7. Print both slices.
// fmt.Println("independent Salary1: ", salaries)
// fmt.Println("independent Salary2: ", indSalary)

// }

func main() {

	// fmt.Println("Hello World")
	// employees := map[int]string{
	// 	101: "Aashish",
	// 	102: "Rahul",
	// }

	// fmt.Println(employees[101])
	// fmt.Println(employees[103]) // if we try to access the key which is not present in the map then it return the default value of that type

	// name, ok := employees[104]

	// if ok {
	// 	fmt.Println("Employee:", name)
	// } else {
	// 	fmt.Println("Employee not found")
	// }

	// var employees map[int]string

	// fmt.Println(employees == nil) // true

	type Employee struct {
		Name       string
		Age        int
		Salary     float64
		Department string
	}

	// emp1 := Employee {
	// 	Name: "Rishabh",
	// 	Age: 25,
	// 	Salary: 50000.0,
	// 	Department: "IT",
	// }

	// fmt.Println( "Details Previous : ", emp1)
	// emp1.Age = 55
	// emp1 = Employee {
	// 	"Aashish",
	// 	 30,
	// 	 60000.0,
	// 	 "HR",
	// }
	// fmt.Println( "Details After : ", emp1)

	// Create a struct named Product with these fields:
	// 1. ID – int
	// 2. Name – string
	// 3. Price – float64
	// 4. InStock – bool
	// 5. Categories – slice of strings

	// type Product struct {
	// 	Id int
	// 	Name string
	// 	Price float64
	// 	InStock bool
	// 	Categories []string
	// }

	// - Create two products.

	product1 := Product{
		Id:         101,
		Name:       "Laptop",
		Price:      1500.00,
		InStock:    true,
		Categories: []string{"Electronics", "Computers"},
	}
	product2 := Product{
		Id:         102,
		Name:       "Mobile",
		Price:      3500.00,
		InStock:    false,
		Categories: []string{"Electronics", "Mobile Devices"},
	}

	// - Print their names and prices.
	fmt.Println("Product Details: ", product1)
	fmt.Println("Product Details: ", product2)

	// - Update the first product's price.
	product1.Price = 2000.00

	// - Add a new category to the second product.
	product2.Categories = append(product2.Categories, "Gadgets")

	// - Print both complete products.
	// fmt.Println("Product Details: ", product1)
	// fmt.Println("Product Details: ", product2)

	product1.Display()
	product2.UpdatePrice(4000)

	fmt.Println("Updated Product Details: ", product1)


}

type Product struct {
	Id         int
	Name       string
	Price      float64
	InStock    bool
	Categories []string
}

func (p Product) Display() {
	fmt.Println("Product:", p.Name)
	fmt.Println("Price:", p.Price)
	fmt.Println("In Stock:", p.InStock)
}

func (p Product) UpdatePrice(newPrice float64) {
    p.Price = newPrice
}