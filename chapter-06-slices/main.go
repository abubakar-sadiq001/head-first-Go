package main

import (
	"fmt"
	"math"
)

// ------------------------------------------
// SLICES
// ------------------------------------------

func severalInts(numbers ...int) {
	fmt.Println(numbers)
}

func severalStrings(strings ...string) {
	fmt.Println(strings)
}

/*
	Only the last parameter in a function definition can be variadic; you

can’t place it in front of required parameters.
*/
func mix(num int, flag bool, strings ...string) {
	fmt.Println(num, flag, strings)
}

/* this function takes any number of float64 arguments and returns the greatest value out of all of them.
 */
func max(numbers ...float64) float64 {
	max := math.Inf(-1)
	for _, number := range numbers {
		if number > max {
			max = number
		}
	}
	return max
}

/*
This function will discard any argument that is below the given minimum or above the given maximum,
returning a slice containing only the arguments that were in the specified
range.
*/
func inRange(min float64, max float64, numbers ...float64) []float64 {
	var result []float64
	for _, number := range numbers {
		if number >= min && number <= max {
			result = append(result, number)
		}
	}
	return result
}

func main() {
	var firstNotes []string        // init an empty slice
	firstNotes = make([]string, 7) // create a slice with seven strings
	firstNotes[0] = "do"
	firstNotes[1] = "re"
	firstNotes[2] = "mi"
	// fmt.Println(firstNotes[0], firstNotes[1])

	primes := make([]int, 5)
	primes[0] = 2
	primes[1] = 3
	// fmt.Println(primes[0])

	fmt.Println(len(firstNotes))
	fmt.Println(len(primes))

	letters := []string{"a", "b", "c"}

	fmt.Println("--- printed using for...loop ---")
	for i := 0; i < len(letters); i++ {
		fmt.Println(letters[i])
	}

	fmt.Println("--- printed using for...range loop ---")
	for _, letter := range letters {
		fmt.Println(letter)
	}

	fmt.Println("--- Slice literals ---")
	secondNotes := []string{"do", "re", "mi", "fa", "so", "la", "ti"}
	fmt.Println(secondNotes[3], secondNotes[6], secondNotes[0])
	multilinePrimes := []int{
		1,
		2,
		3,
	}
	fmt.Println(multilinePrimes[0], multilinePrimes[1], multilinePrimes[2])

	fmt.Println("--- Underlying slice from array ---")
	underlyingArray := [5]string{"a", "b", "c", "d", "e"}

	slice1 := underlyingArray[0:3]
	fmt.Println(slice1, "// slice 1")

	i, j := 1, 4
	slice2 := underlyingArray[i:j]
	fmt.Println(slice2, "// slice 2")

	slice3 := underlyingArray[2:5]
	fmt.Println(slice3, "// slice 3")

	slice4 := underlyingArray[:3]
	fmt.Println(slice4, "// slice 4")

	slice5 := underlyingArray[1:]
	fmt.Println(slice5, "// slice 5")

	fmt.Println("--- Append slice ---")
	slice := []string{"a", "b"}
	fmt.Println(slice, len(slice))
	slice = append(slice, "c")
	fmt.Println(slice, len(slice))
	slice = append(slice, "d", "e")
	fmt.Println(slice, len(slice))

	/* When we assign a value to an
	element of the s4 slice, we can see the change reflected in s3, because s4
	and s3 happen to share the same underlying array */
	// s1 := []string{"s1", "s1"}
	// s2 := append(s1, "s2", "s2")
	// s3 := append(s2, "s3", "s3")
	// s4 := append(s3, "s4", "s4")
	// fmt.Println(s1, s2, s3, s4)
	// s4[0] = "XX"
	// fmt.Println(s1, s2, s3, s4)

	/* So when calling append, it’s conventional to just assign the return value
	back to the same slice variable you passed to append. You don’t need to
	worry about whether two slices have the same underlying array if you’re
	only storing one slice! */
	s1 := []string{"s1", "s1"}
	s1 = append(s1, "s2", "s2")
	s1 = append(s1, "s3", "s3")
	s1 = append(s1, "s4", "s4")
	fmt.Println(s1)

	fmt.Println("--- Slices and zero values ---")
	floatSlice := make([]float64, 10)
	boolSlice := make([]bool, 10)
	fmt.Println(floatSlice[9], boolSlice[5])

	var testSlice []int
	fmt.Printf("%#v\n", testSlice)
	fmt.Println(len(testSlice))

	var testSlice2 []string
	if len(testSlice2) == 0 {
		testSlice2 = append(testSlice2, "First items")
	}
	fmt.Printf("%#v\n", testSlice2)

	fmt.Println("--- Variadic function ---")
	intSlice := []int{1, 2, 3}
	severalInts(intSlice...)
	severalInts(intSlice...)

	stringSlice := []string{"a", "b", "c", "d"}
	// severalStrings("a", "b")
	severalStrings(stringSlice...)
	severalStrings()

	mix(10, true, stringSlice...)

	fmt.Println(max(71.8, 56.2, 89.5))
	fmt.Println(max(71.8, 56.2, 98.5, 92.3))

	fmt.Println(inRange(1, 100, -12.5, 3.2, 0, 50, 103.5))
	fmt.Println(inRange(-10, 10, 4.1, 12, -12, -5.2))

	fmt.Println(sum(1, 2, 4, 9))
	fmt.Println(sum(7))
}

func sum(numbers ...int) int {
	var sum int = 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}
