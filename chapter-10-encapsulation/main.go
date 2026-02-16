package main

import (
	"fmt"
	"head-first-go/chapter-10-encapsulation/calendar"
	geo "head-first-go/chapter-10-encapsulation/exercise"
	"log"
)

// ------------------------------------------
// ENCAPSULATION & EMBEDDING
// ------------------------------------------

func main() {
	date := calendar.Date{}
	// err := date.SetYear(1)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println(date.Year)

	// errMonth := date.SetMonth(12)
	// if errMonth != nil {
	// 	log.Fatal(errMonth)
	// }
	// fmt.Println(date.Month)

	// errDay := date.SetDay(27)
	// if errDay != nil {
	// 	log.Fatal(errDay)
	// }
	// fmt.Println(date.Day)

	err := date.SetYear(2026)
	if err != nil {
		log.Fatal(err)
	}
	err = date.SetMonth(01)
	if err != nil {
		log.Fatal(err)
	}
	err = date.SetDay(25)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(date)

	fmt.Println(date.Year())
	fmt.Println(date.Month())
	fmt.Println(date.Day())

	// date = calendar.Date{year: 0, month: 0, day: -2}
	// fmt.Println(date)

	fmt.Println("--- FILL-IN-BLANK EXERCISE ---")
	geo.Exercise()

	fmt.Println("--- Event package ---")
	event := calendar.Event{}
	err2 := event.SetYear(2026)
	if err2 != nil {
		log.Fatal(err2)
	}

	err2 = event.SetMonth(1)
	if err2 != nil {
		log.Fatal(err2)
	}
	err2 = event.SetDay(25)
	if err2 != nil {
		log.Fatal(err2)
	}
	fmt.Println(event.Year())
	fmt.Println(event.Month())
	fmt.Println(event.Day())

	errTitle := event.SetTitle("hello world, this is long")
	if errTitle != nil {
		log.Fatal(errTitle)
	}
	fmt.Println(event.Title())
}
