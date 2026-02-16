package main

import (
	"fmt"
)

// ------------------------------------------
// CONDITIONALS && LOOPS
// ------------------------------------------

var a = "a"

func main() {
	// // Checks the current year
	// // var now time.Time = time.Now()
	// // var year = now.Year()
	// // fmt.Println(year)

	// broked := "G# r#ck"
	// replace := strings.NewReplacer("#", "o")
	// fixed := replace.Replace(broked)
	// fmt.Println(fixed)

	/*
		if 10 >= 10 && 10 < 7 {
			fmt.Println("I\"ll be printed")
		} else {
			fmt.Println("I won't be printed")
		}
	*/

	/*
		fileInfo, err := os.Stat("C:/Users/abuba/Documents/condem buyer.txt")

		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(fileInfo)
	*/

	// s := "\t sorrounded by space \n"
	// fmt.Println(strings.TrimSpace(s))

	// pass_fail program reports wether a grade is passed or failed
	// fmt.Print("Enter a grade: ")
	// reader := bufio.NewReader(os.Stdin)
	// input, err := reader.ReadString('\n')

	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println(input)

	// output := strings.TrimSpace(input)
	// grade, err := strconv.ParseFloat(output, 64)
	// var status string

	// if grade >= 60 {
	// 	status = "passed"

	// } else {
	// 	status = "failed"
	// }
	// fmt.Println("The grade of", grade, "is", status)

	/*
			EXERCISE
		Some of the lines of code below will result in a compile error, because
		they refer to a variable that is out of scope. Cross out the lines that have

	*/
	/* a = "a"
	b := "b"
	if true {
		c := "c"
		if true {
			d := "d"
			fmt.Println(a)
			fmt.Println(b)
			fmt.Println(c)
			fmt.Println(d)
		}
		fmt.Println(a)
		fmt.Println(b)
		fmt.Println(c)
	}
	fmt.Println(a)
	fmt.Println(b)
	*/

	// LOOPS
	// for x := 0; x <= 5; x++ {
	// 	fmt.Println("X is", x)
	// }

	// for x := 10; x >= 5; x-- {
	// 	fmt.Println("Reversable X is", x)
	// }

	// var i int
	// for i = 0; i <= 10; i++ {
	// 	fmt.Println("i is:", i)
	// }

	// for x := 1; x <= 3; x++ {
	// 	fmt.Println("Before break")
	// 	break
	// 	fmt.Println("After break")

	// }
	// fmt.Println("After loop")

	// fileInfo, err := os.Stat("C:/Users/abuba/Documents/1. HTML, CSS, and JavaScript to bec.txt")

	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Println(fileInfo.Size())

	fmt.Printf("A float %f\n", 3.1415)
	fmt.Printf("An integer %d\n", 2)
	fmt.Printf("A string %s\n", "hello")
	fmt.Printf("A boolean %t\n", false)
	fmt.Printf("Values: %v %v  %v\n", 1.2, "\t", true)
	fmt.Printf("Values: %#v %#v  %#v\n", 1.2, "\t", true)
	fmt.Printf("Types: %T %T  %T\n", 1.2, "\t", true)
	fmt.Printf("Percent sign: %%\n")

	fmt.Printf("%%.1f: %.2f\n", 2.8198)
}
