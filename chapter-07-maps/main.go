package main

import (
	"fmt"
	"sort"
)

// ------------------------------------------
// MAPS
// ------------------------------------------

func main() {
	// var ranks map[string]int
	// ranks := make(map[string]int)
	// ranks["gold"] = 1
	// ranks["silver"] = 2
	// ranks["bronze"] = 3

	// fmt.Println(ranks["bronze"])
	// fmt.Println(ranks["gold"])

	// elements := make(map[string]string)
	// elements["H"] = "Hydrogen"
	// elements["Li"] = "Lithium"
	// fmt.Println(elements["H"])
	// fmt.Println(elements["Li"])

	isPrime := make(map[int]bool)
	isPrime[4] = false
	isPrime[7] = true
	fmt.Println(isPrime[4])
	fmt.Println(isPrime[7])

	fmt.Println("--- Map literals ---")
	ranks := map[string]int{
		"bronze": 3,
		"silver": 2,
		"gold":   1,
	}
	fmt.Println(ranks["bronze"])
	fmt.Println(ranks["gold"])

	elements := map[string]string{
		"H":  "Hydrogen",
		"Li": "Lithium",
	}
	fmt.Println(elements["H"])
	fmt.Println(elements["Li"])

	numbers := map[string]string{}
	numbers["Assigned"] = "hey there"
	// fmt.Println(numbers["Assigned"])
	// fmt.Println(numbers["Not Assigned"])

	counters := make(map[string]int)
	counters["a"]++
	counters["a"]++
	counters["c"]++
	// fmt.Println(counters["a"], counters["b"], counters["c"])

	/* myMap := map[string]int{"a": 3, "b": 0}
	var value int
	var ok bool
	value, ok = myMap["a"]
	fmt.Println(value, ok)
	value, ok = myMap["b"]
	fmt.Println(value, ok)
	value, ok = myMap["c"]
	fmt.Println(value, ok) */

	fmt.Println("--- Grade status function ---")
	status("Alma")
	status("Carl")

	fmt.Println("--- Deleting a key ---")
	var ok bool
	ranks2 := make(map[string]int)
	var rank int
	ranks2["bronze"] = 3
	rank, ok = ranks2["bronze"]
	fmt.Printf("rank: %d ok: %v\n", rank, ok)
	delete(ranks2, "bronze")
	rank, ok = ranks2["bronze"]
	fmt.Printf("rank: %d ok: %v\n", rank, ok)

	isPrime2 := make(map[int]bool)
	var prime bool
	isPrime[5] = true
	prime, ok = isPrime[5]
	fmt.Printf("isPrime: %v ok: %v\n", prime, ok)
	delete(isPrime2, 5)
	prime, ok = isPrime2[5]
	fmt.Printf("isPrime: %v ok: %v\n", prime, ok)

	fmt.Println("--- Looping through maps ---")
	grades := map[string]float64{"Alma": 74.2, "Rohit": 86.5, "Carl": 59.7}
	var names []string
	for name := range grades {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf("%s has a grade of %.1f%%\n", name, grades[name])
	}
}

func status(name string) {
	grades := map[string]float64{"Alma": 0, "Rohit": 86.5}
	grade, ok := grades[name]
	if !ok {
		fmt.Printf("No grade recorded for %s.\n", name)
	} else if grade < 60 {
		fmt.Printf("%s is failing!\n", name)
	}
}
