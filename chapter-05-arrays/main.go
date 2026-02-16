package main

import (
	"fmt"
	"time"
)

// ------------------------------------------
// ARRAYS
// ------------------------------------------

var secondNotes [7]string = [7]string{"do", "re", "mi", "fa", "so", "la", "ti"}
var secondPrimes [5]int = [5]int{2, 3, 5, 7, 11}

func main() {
	/* by defult When an array is created, all the values it contains are initialized to the
	zero value for the type the array holds. */

	fmt.Println("--- Array of strings ---")
	var firstNotes [7]string
	firstNotes[0] = "do"
	firstNotes[1] = "re"
	firstNotes[2] = "mi"
	// fmt.Println(firstNotes[0])
	// fmt.Println(firstNotes[1])
	// fmt.Println(firstNotes[3])
	// fmt.Println(firstNotes[4])

	fmt.Println("--- Array of integers ---")
	var primes [5]int
	primes[0] = 2
	primes[1] = 3
	primes[2]++
	primes[3]++
	// fmt.Println(primes[0])
	// fmt.Println(primes[1])
	// fmt.Println(primes[2])
	// fmt.Println(primes[3])

	fmt.Println("--- Array of time.Time values ---")
	var dates [3]time.Time
	dates[0] = time.Unix(1257894000, 0)
	dates[1] = time.Unix(1447920000, 0)
	dates[2] = time.Unix(1508632200, 0)
	// fmt.Println(dates[2])

	fmt.Println("--- Array Literals ---")

	// fmt.Println(secondNotes[3], secondNotes[6], secondNotes[0])

	fmt.Println(secondPrimes[0], secondPrimes[2], secondPrimes[4])

	weekDays := [7]string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	fmt.Println(weekDays)
	fmt.Printf("%#v \n", weekDays) // format arrays as they would appear in Go code

	fmt.Println("--- Accessing array elements within a loop --- ")
	for i := 0; i < len(firstNotes); i++ { // loop through 0, 1, 2
		fmt.Println(i, weekDays[i]) // print the element at the current index
	}

	fmt.Println("--- Checking array length with the len function ---")
	fmt.Println(len(weekDays))
	fmt.Println(len(primes))

	loopWithForRange()
}

// Lopping arrays with range
func loopWithForRange() {
	fmt.Println("--- Looping over arrays safely with “for...range” ---")

	for _, note := range secondNotes {
		fmt.Println(note)
	}

}
