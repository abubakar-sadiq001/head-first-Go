package main

import (
	"fmt"
	"head-first-go/chapter-14-automated-testing/prose"
)

// ------------------------------------------
// AUTOMATED TESTING
// ------------------------------------------

func main() {
	phrases := []string{"my parents", "a rodeo clown"}
	fmt.Println("A photo of", prose.JoinWithCommas(phrases))
	phrases = []string{"my parents", "a rodeo clown", "a prize bull"}
	fmt.Println("A photo of", prose.JoinWithCommas(phrases))
	phrases = []string{"my parents"}
	fmt.Println("A photo of", prose.JoinWithCommas(phrases))
	phrases = []string{"apple", "orange", "pear"}
	fmt.Println(prose.JoinWithCommas(phrases))
	phrases = []string{"apple", "orange"}
	fmt.Println(prose.JoinWithCommas(phrases))
	phrases = []string{"apple"}
	fmt.Println(prose.JoinWithCommas(phrases))

}
