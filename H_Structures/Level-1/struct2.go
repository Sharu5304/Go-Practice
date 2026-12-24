//Employee Annual Salary Calculation

package main

import "fmt"

type Employee struct {
	id     int
	name   string
	salary float64
}

func main() {

	var e1 Employee

	fmt.Println("Enter Employee ID:")
	fmt.Scan(&e1.id)

	fmt.Println("Enter Employee Name:")
	fmt.Scan(&e1.name)

	fmt.Println("Enter Monthly Salary:")
	fmt.Scan(&e1.salary)

	annualSalary := e1.salary * 12

	fmt.Println("\nEmployee Details")
	fmt.Println("ID:", e1.id)
	fmt.Println("Name:", e1.name)
	fmt.Println("Monthly Salary:", e1.salary)
	fmt.Println("Annual Salary:", annualSalary)
}
