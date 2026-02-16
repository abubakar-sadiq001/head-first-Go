package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"reflect"
)

// ------------------------------------------
// FUNCTION DECLARATIONS
// ------------------------------------------

// func sayHi() {
// 	fmt.Println(("Hi!"))
// }

func repeatLine(line string, times int) string {
	var str *string
	for i := 0; i < times; i++ {
		*str = line
		fmt.Println(&str)
	}
	return *str
}

func functionA(a int, b int) {
	fmt.Println(a + b)
}

func functionB(a int, b int) {
	fmt.Println(a * b)
}

func functionC(a bool) {
	fmt.Println(!a)
}

func functionD(a string, b int) {
	for i := 0; i < b; i++ {
		fmt.Println(a)
	}
}

// DOUBLE FUNCTION
func double(number *int) {
	*number *= 2
	fmt.Println(*number)
}

// NEGATE FUNC
func negate(myBoolean *bool) {
	*myBoolean = !*myBoolean
}

func status(grade float64) string {
	if grade < 60 {
		return "failing"
	}
	return "passing"
}

func manyReturns() (int, bool, string) {
	return 1, true, "hello"
}

func floatParts(number float64) (integerPart int, fractionalPart float64) {
	wholeNumber := math.Floor(number)
	return int(wholeNumber), number - wholeNumber
}

// Pool Puzzle - Excercise
/* Your job is to take code snippets from the pool and place them into the
blank lines in the code. Don’t use the same snippet more than once, and
you won’t need to use all the snippets. Your goal is to make code that will
run and produce the output shown.*/

// POOL - "errors, nil, err, divide, float64, error, quotient, divisor"
func divide(divideend float64, divisor float64) (float64, error) {
	if divisor == 0.0 {
		return 0, errors.New("can't divide by 0")
	}
	return divideend / divisor, nil
}

// This function calculates the amount of paint needed to paint all the given walls.
func paintNeeded(width float64, height float64) (float64, error) {
	if width < 0 {
		return 0, fmt.Errorf("a width of %0.2f is invalid", width)
	}
	if height < 0 {
		return 0, fmt.Errorf("a height of %0.2f is invalid", height)
	}
	area := width * height
	return area / 10.0, nil
}

// EXERCISE - CODE MAGNET
/* The program should declare myInt as an integer variable, and
myIntPointer as a variable that holds an integer pointer. Then it should
assign a value to myInt, and assign a pointer to myInt as the value of
myIntPointer. Finally, it should print the value at myIntPointer. */
func pointerMagnet() {
	var myInt int
	var myIntPointer *int
	myInt = 42
	myIntPointer = &myInt
	fmt.Println(myIntPointer)
}

// USING POINTERS WITH FUNCTIONS
func createPointer() *float64 {
	var myFloat = 98.5
	return &myFloat
}

// POINTERS TO FUNCTIONS AS ARGUMENTS
func printPointer(myBoolPointer *bool) {
	fmt.Println(*myBoolPointer)
}

func main() {
	// sayHi()
	// repeatLine("hello", 3)
	fmt.Println(repeatLine("@", 4))

	fmt.Println("--- PAINT FUNC CALLS ---")
	var amount, total float64

	amount, paintErr := paintNeeded(4.2, 3.0)
	if paintErr != nil {
		log.Fatal(paintErr)
	}

	fmt.Printf("%0.2f liters needed\n", amount)
	total += amount

	// amount, err := paintNeeded(5.2, -3.5)
	// fmt.Printf("%0.2f liters needed\n", amount)
	// total += amount
	// fmt.Printf("Total: %0.2f liters\n", total)
	// paintNeeded(5.0, 3.3)

	// fmt.Println("--- FIRST CALL START ---")
	// functionA(2, 3)   // 5
	// functionB(2, 3)   // 6
	// functionC(true)   // false
	// functionD("$", 4) // $ $ $ $
	// fmt.Println("--- FIRST CALL END ---")

	// fmt.Println("--- SECOND CALL START ---")
	// functionA(5, 6)    // 11
	// functionB(5, 6)    // 30
	// functionC(false)   // false
	// functionD("ha", 3) // ha ha ha
	// fmt.Println("--- SECOND CALL END ---")

	fmt.Println("--- DOUBLE FUNC ---")
	// dozen := double(6.0)
	// fmt.Println(dozen)
	// fmt.Println(double(4.2))
	intAmount := 6
	double(&intAmount)
	fmt.Println(intAmount)

	fmt.Println("--- NEGATE FUNC ---")
	truth := true
	negate(&truth)
	fmt.Println(truth)
	lies := false
	negate(&lies)
	fmt.Println(lies)

	// //
	// fmt.Println(strings.ToTitle("--- return statement calls ---"))
	// fmt.Println(status(60.1))
	// fmt.Println(status(59))

	// fmt.Println("--- Printing Errors ---")
	// err := fmt.Errorf("a height of %0.2f is invalid", -2.33333)
	// fmt.Println(err.Error())
	// fmt.Println(err)

	// fmt.Println("--- MULTIPLE RETURN VALUES FUNC ---")
	// myInt, myBool, myString := manyReturns()
	// fmt.Println(myInt, myBool, myString)

	// cans, remainder := floatParts(1.26)
	// fmt.Println(cans, remainder)

	// fmt.Println("--- POOL PUZZLE EXCERCISE ---")
	// quotient, err := divide(5.6, 0.0)
	// if err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Printf("%0.2f\n", quotient)
	// }

	fmt.Println("--- POINTERS ---")
	var myInt2 int
	fmt.Println(reflect.TypeOf(&myInt2))
	var myFloat2 float64
	fmt.Println(reflect.TypeOf(&myFloat2))
	var myBool2 bool
	fmt.Println(reflect.TypeOf(&myBool2))

	fmt.Println("--- POINTERS WITH VALUES ---")
	// myIntPointerVal := 4
	// myIntPointer := &myIntPointerVal
	// fmt.Println(myIntPointer)
	// fmt.Println(*myIntPointerVal)

	num := 4
	ptr := &num
	*ptr = 8
	// fmt.Println("Address", ptr)
	fmt.Println("value stored at the pointer", *ptr)
	fmt.Println("Value of num", num)

	fmt.Println("--- EXERCISE CODE MAGNET ---")
	pointerMagnet()

	fmt.Println("--- USING POINTERS WITH FUNCTIONS ---")
	var myFloatPointer *float64 = createPointer()
	fmt.Println(*myFloatPointer)

	fmt.Println("--- POINTERS TO FUNCTIONS AS ARGUMENTS ---")
	var boolPointerVal bool = true
	printPointer(&boolPointerVal) // prints value in address
	fmt.Println(&boolPointerVal)

}
