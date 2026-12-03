package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")

	var a int = 10
	var b int = 5

	var x float64 = 10.5
	var y float64 = 2.5

	fmt.Println("Addition:", a+b)
	fmt.Println("Subtraction:", a-b)
	fmt.Println("Multiplication:", a*b)

	fmt.Println("Addition:", x+y)
	fmt.Println("Subtraction:", x-y)
	fmt.Println("Multiplication:", x*y)
}
