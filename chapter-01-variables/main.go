package main

import (
	"fmt"
)

// ------------------------------------------
// VARIABLES
// ------------------------------------------

func main() {
	// VAR DECLARATION
	// var quantity int
	// var length, width float64
	// var customerName string

	// VAR ASSIGNMENT
	// quantity = 4
	// length, width = 1.2, 2.4
	// customerName = "Damon Cole"

	// USING THE VARS
	// fmt.Println(customerName)
	// fmt.Println("has ordered", quantity, "sheets")
	// fmt.Println("each with an area of")
	// fmt.Println(length*width, "square metres")

	// DECLARING VARS & ASSIGNING VALUES
	// var quantity = 4
	// var length, width = 1.2, 2.4
	// var customerName = "Damon Cole"

	// fmt.Println(customerName)
	// fmt.Println("has ordered", quantity, "sheets")
	// fmt.Println("each with an area of")
	// fmt.Println(length*width, "square metres")

	// DEFAULT ZERO VALUE FOR DECLARED VARS
	// var myInt int
	// var myFloat float64
	// var myString string
	// var myBool bool

	// fmt.Println(myInt, myFloat, myString, myBool)

	// EXCERCISE
	// var originalContent = 10
	// var eatenCount = 4

	// fmt.Println("I started with", originalContent, "apples.")
	// fmt.Println("Some jerk ate", eatenCount, "apples.")
	// fmt.Println("There are", originalContent-4, "apples left.")

	// SHORT HAND VAR DECLARATION & ASSIGNMENT
	// quantity := 4
	// length, width := 1.2, 2.4
	// customerName := "Damon Cole"

	// fmt.Println(customerName)
	// fmt.Println("has ordered", quantity, "sheets")
	// fmt.Println("each with an area of")
	// fmt.Println(length*width, "square metres")

	// TYPE CONVERSIONS
	var length float64 = 3.75
	// var width int = 2
	// length = float64(width)

	var width int = 2
	width = int(length)
	fmt.Println(width)

	fmt.Println("Area is", length*float64(width))
	fmt.Println("length > width ?", length > float64(width))
	// EXCERCISE
	var price int = 100
	fmt.Println("Price is", price, "dollars")

	var taxtRate float64 = 0.08
	var tax float64 = float64(price) * taxtRate
	fmt.Println("Tax is", tax, "dollars")

	var total float64 = float64(price) + tax
	fmt.Println("Total cost is", total, "dollars")

	var availableFunds int = 120
	fmt.Println(availableFunds, "dollars available")
	fmt.Println("Within the budget ?", total <= float64(availableFunds))
}
