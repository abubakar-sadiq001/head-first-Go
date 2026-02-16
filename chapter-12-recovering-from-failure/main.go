package main

import (
	"fmt"
)

// ------------------------------------------
// RCOVERING FROM FAILURE
// ------------------------------------------

func recurses() {
	fmt.Println("Ohh no, i'm stuck!")
	recurses()
}

func count(start int, end int) {
	fmt.Println(start)
	if start < end {
		count(start+1, end)
	}

}

func calmDown() {
	fmt.Println(recover())
}

func freakOut() {
	defer calmDown()
	fmt.Println("Hey there 👋")
	panic("oh no")
}

func main() {
	// recurses()
	// count(1, 3)
	freakOut()

	// numbers, err := sum.GetFloats(os.Args[1])
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// var sum float64 = 0
	// for _, number := range numbers {
	// 	sum += number
	// }
	// fmt.Printf("%.2f", sum)
}
