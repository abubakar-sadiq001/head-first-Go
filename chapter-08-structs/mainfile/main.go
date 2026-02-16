package main

import (
	"fmt"
	"head-first-go/chapter-08-structs/magazine"
)

func main() {
	// address := magazine.Address{Street: "123 Oak St",
	// 	City:       "Ontario",
	// 	State:      "NE",
	// 	PostalCode: "68111"}
	// fmt.Println(address)

	fmt.Println("--- Subscriber ---")
	// subscriber := magazine.Subscriber{Name: "John Doe", Rate: 4.99, Active: true}
	subscriber := magazine.Subscriber{Name: "John Doe"}
	subscriber.Street = "123 Oak St"
	subscriber.City = "Ontario"
	subscriber.State = "NE"
	subscriber.PostalCode = "68111"
	// fmt.Println("Subscriber Name:", subscriber.Name)
	fmt.Println("Street:", subscriber.Street)
	fmt.Println("City:", subscriber.City)
	fmt.Println("State:", subscriber.State)
	fmt.Println("Postal Code:", subscriber.PostalCode)

	fmt.Println("--- Employee ---")
	employee := magazine.Subscriber{Name: "Joy Carr"}
	employee.Street = "798 Express Way"
	employee.City = "Carlifonia"
	employee.State = "New York"
	employee.PostalCode = "97222"
	// fmt.Println("Employee Name:", employee.Name)
	fmt.Println("Street:", employee.Street)
	fmt.Println("City:", employee.City)
	fmt.Println("State:", employee.State)
	fmt.Println("Postal Code:", employee.PostalCode)

	// var employee magazine.Employee
	// employee.Name = "Bill Mids"
	// employee.Salary = 60000
	// fmt.Println(employee.Name)
	// fmt.Println(employee.Salary)

}
