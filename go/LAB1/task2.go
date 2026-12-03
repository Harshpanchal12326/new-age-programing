package main

import (
	"fmt"
	"strconv"
)

func readInt(prompt string) int {
	for {
		var input string
		fmt.Print(prompt)
		_, scanErr := fmt.Scanln(&input)
		num, err := strconv.Atoi(input)
		if scanErr != nil || err != nil {
			fmt.Println("Invalid input! Please enter an integer.")
			continue
		}
		if num < -1000 || num > 1000 {
			fmt.Println("Out of range! Enter a value between -1000 and 1000.")
			continue
		}
		return num
	}
}

func readFloat(prompt string) float64 {
	for {
		var input string
		fmt.Print(prompt)
		_, scanErr := fmt.Scanln(&input)
		num, err := strconv.ParseFloat(input, 64)
		if scanErr != nil || err != nil {
			fmt.Println("Invalid input! Please enter a float.")
			continue
		}
		if num < -1000 || num > 1000 {
			fmt.Println("Out of range! Enter a value between -1000 and 1000.")
			continue
		}
		return num
	}
}

func main() {
	a := readInt("Enter first integer (-1000 to 1000): ")
	b := readInt("Enter second integer (-1000 to 1000): ")

	fmt.Println("Integer Addition:", a+b)
	fmt.Println("Integer Subtraction:", a-b)
	fmt.Println("Integer Multiplication:", a*b)

	fmt.Println()
	x := readFloat("Enter first float (-1000 to 1000): ")
	y := readFloat("Enter second float (-1000 to 1000): ")

	fmt.Println("Float Addition:", x+y)
	fmt.Println("Float Subtraction:", x-y)
	fmt.Println("Float Multiplication:", x*y)
}
