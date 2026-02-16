package main

import (
	"fmt"
	"head-first-go/chapter-05-arrays/datafile"
	"log"
	"sort"
)

func main() {
	lines, err := datafile.GetStrings("votes.txt")
	if err != nil {
		log.Fatal(err)
	}

	counts := make(map[string]int)
	var sliceOrder []string
	for _, line := range lines {
		counts[line]++
	}

	for count := range counts {
		sliceOrder = append(sliceOrder, count)
	}
	sort.Strings(sliceOrder)

	for _, name := range sliceOrder {
		fmt.Printf("Votes for %s: %d\n", name, counts[name])
	}

	// var names []string
	// var counts []int
	// for _, line := range lines {
	// 	matched := false
	// 	for i, name := range names {
	// 		if name == line { // if this lines matches the current name
	// 			counts[i]++    // increment the corresponding count
	// 			matched = true // mark true if a match is found
	// 		}
	// 	}
	// 	if matched == false { // if no match was found
	// 		names = append(names, line) // add it as a new name
	// 		counts = append(counts, 1)  // add new count
	// 	}
	// }
	// for i, name := range names {
	// 	fmt.Printf("%s: %d\n", name, counts[i])
	// }
}
