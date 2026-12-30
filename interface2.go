package main

import "fmt"

type Shape interface {
	Area() float64
}

type Recutangle struct {
	Width  float64
	Height float64
	area   float64
}

type Circle struct {
	Radius float64
	area   float64
}

func PrintArea(s Shape) {
	fmt.Println("Area:", s.Area())
}

func (r Recutangle) Area() float64 {
	return r.Width * r.Height
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

func main() {

	rectangeArea := Recutangle{Width: 5, Height: 10}
	PrintArea(rectangeArea)

	circleArea := Circle{Radius: 7}
	PrintArea(circleArea)

}
