package main

import (
	"fmt"
	"math"
	"reflect"
	"strings"
)

func main() {
	// ------------------------------------------
	// THE FMT PACKAGE & PRINTLN FUNCTION
	// ------------------------------------------
	fmt.Println("Hello, Go!")
	fmt.Println(math.Floor(2.75))
	fmt.Println(strings.Title("head first go"))
	fmt.Println(30)
	// SPECIAL CHARS
	fmt.Println("### STRINGS CHARS ###")
	fmt.Println("Hello, \nGo!")
	fmt.Println("Hello, \tGo!")
	fmt.Println("Quotes: \"\"")
	fmt.Println("Backslash: \\")
	// RUNES
	fmt.Println("### RUNES ###")
	fmt.Println('A')
	fmt.Println('B')
	fmt.Println('\t')
	fmt.Println('\n')
	fmt.Println('\\')
	// TYPES
	fmt.Println("### TYPES ###")
	fmt.Println(reflect.TypeOf(42))
	fmt.Println(reflect.TypeOf(3.1415))
	fmt.Println(reflect.TypeOf(true))
	fmt.Println(reflect.TypeOf("Hello, Go!"))
}
