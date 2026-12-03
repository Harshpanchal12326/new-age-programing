package main

import "fmt"

func main() {
	fmt.Println("=== 1. Slice Operations ===")
	students := []string{"Harsh", "Adit", "Subrajeet"}
	fmt.Println("Initial slice:", students)

	students = append(students, "Aman")
	fmt.Println("After add:", students)

	students[1] = "Rohan"
	fmt.Println("After update index 1:", students)

	index := 1
	students = append(students[:index], students[index+1:]...)
	fmt.Println("After remove index 1:", students)

	fmt.Println("\n=== 2. Map Operations ===")
	marks := map[string]int{"Math": 85, "Science": 90}
	fmt.Println("Initial map:", marks)

	marks["English"] = 88
	fmt.Println("After insert English:", marks)

	val, found := marks["Science"]
	fmt.Println("Lookup Science:", val, "Found:", found)
	fmt.Println("Map after lookup:", marks)

	delete(marks, "Math")
	fmt.Println("After delete Math:", marks)
}
