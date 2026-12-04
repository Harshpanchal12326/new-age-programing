package main

import "fmt"

func main() {
	var a, b float64
	var op string

	fmt.Print("Enter first number: ")
	fmt.Scan(&a)
	fmt.Print("Enter second number: ")
	fmt.Scan(&b)
	fmt.Print("Enter operator (+, -, *, /): ")
	fmt.Scan(&op)

	switch op {
	case "+":
		fmt.Printf("Result: %.2f\n", a+b)
	case "-":
		fmt.Printf("Result: %.2f\n", a-b)
	case "*":
		fmt.Printf("Result: %.2f\n", a*b)
	case "/":
		if b == 0 {
			fmt.Println("Cannot divide by zero")
		} else {
			fmt.Printf("Result: %.2f\n", a/b)
		}
	default:
		fmt.Println("Invalid operator")
	}

	var n int
	fmt.Print("Enter an integer n: ")
	fmt.Scan(&n)

	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %d = %d\n", n, i, n*i)
	}

	if n%2 == 0 {
		fmt.Println(n, "is even")
	} else {
		fmt.Println(n, "is odd")
	}
}
