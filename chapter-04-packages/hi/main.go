package main

// ------------------------------------------
// PACKAGES & IMPORTS
// ------------------------------------------

import (
	"fmt"
	calc "head-first-go/chapter-04-packages/calculate"
	"head-first-go/chapter-04-packages/greeting"
	"head-first-go/chapter-04-packages/greeting/deutsch"
	"log"

	"github.com/abubakar-sadiq001/keyboard-package"
)

func main() {
	greeting.Hello()
	greeting.Hi()

	fmt.Println(calc.Add(1, 2))
	fmt.Println(calc.Subtract(7, 3))

	// fmt.Print("Enter a grade: ")
	// grade, err := keyboard.GetFloat()

	// if err != nil {
	// 	log.Fatal(err)
	// }

	// var status string

	// if grade >= 60 {
	// 	status = "passed"

	// } else {
	// 	status = "failed"
	// }
	// fmt.Println("The grade of", grade, "is", status)

	// to celcius converts a temperature
	print("Enter a temperature in Farenheight: ")
	FarenHeight, err := keyboard.GetFloat()
	if err != nil {
		log.Fatal(err)
	}

	celcius := (FarenHeight - 32) * 5 / 9
	fmt.Printf("%0.2f degrees Celcius\n", celcius)

	deutsch.Hallo()
	deutsch.GutenTag()
}
