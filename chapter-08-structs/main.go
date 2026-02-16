package main

import (
	"fmt"
)

// ------------------------------------------
// STRUCTS
// ------------------------------------------

type part struct {
	desciption string
	count      int
}

type car struct {
	name     string
	topSpeed int
}

type subscriber struct {
	name   string
	rate   float64
	active bool
}

func showInfo(p part) {
	fmt.Println("Description:", p.desciption)
	fmt.Println("Count:", p.count)
}

func minimumOrder(description string) part {
	var p part
	p.desciption = description
	p.count = 100
	return p
}

func printInfo(s *subscriber) {
	fmt.Println("Name:", s.name)
	fmt.Println("Monthly rate:", s.rate)
	fmt.Println("Active?", s.active)
}

func defaultSubscriber(name string) *subscriber {
	var s subscriber
	s.name = name
	s.rate = 5.99
	s.active = true
	return &s
}

// EXERCISE 1
type student struct {
	name  string
	grade float64
}

func printStudentInfo(s student) {
	// fmt.Printf("Name: %s\n", s.name)
	// fmt.Printf("Grade: %.2f\n", s.grade)
}

func applyDiscount(s *subscriber) {
	s.rate = 4.99
	fmt.Println(&s.rate)
}

type pointerStruct struct {
	myField int
}

// EXERCISE 2
type part2 struct {
	description string
	count       int
}

func doublePart(p *part2) {
	p.count *= 2
}

type user struct {
	name string
	age  int
	job  string
}

func main() {

	var myStruct struct {
		number float64
		name   string
		toggle bool
	}

	myStruct.number = 3.14
	myStruct.name = "pie"
	myStruct.toggle = true
	fmt.Println(myStruct.number)
	fmt.Println(myStruct.name)
	fmt.Println(myStruct.toggle)
	// fmt.Printf("%#v\n", myStruct)

	fmt.Println("--- magazine subscriber data ---")
	// var subscriber struct {
	// 	name   string
	// 	rate   float64
	// 	active bool
	// }
	var subscriber1 subscriber
	// subscriber.name = "Aman Singh"
	// subscriber.rate = 4.99
	// subscriber.active = true
	// fmt.Println("Name:", subscriber.name)
	// fmt.Println("Monthly rate:", subscriber.rate)
	// fmt.Println("Active?:", subscriber.active)
	subscriber1.name = "Aman Singh"
	fmt.Println("Name:", subscriber1.name)
	var subscriber2 subscriber
	subscriber2.name = "Beth Ryan"
	fmt.Println("Name:", subscriber2.name)

	var porsche car
	porsche.name = "Porsche 911 R"
	porsche.topSpeed = 323
	fmt.Println("Name:", porsche.name)
	fmt.Println("Top speed:", porsche.topSpeed)

	var bolts part
	bolts.desciption = "Hex bolts"
	bolts.count = 24
	fmt.Println("Description:", bolts.desciption)
	fmt.Println("Count:", bolts.count)

	fmt.Println("--- Function return type struct ---")
	showInfo(bolts)
	p := minimumOrder("Hex bolts")
	fmt.Println(p.desciption, p.count)

	fmt.Println("--- Struct pointers ---")
	defaultSub1 := defaultSubscriber("Aman Singh")
	// defaultSub1.rate = 4.99
	// printInfo(defaultSub1)

	defaultSub2 := defaultSubscriber("John Doe")
	printInfo(defaultSub2)

	fmt.Println("--- EXERCISE 1 ---")
	// var info student
	// info.name = "Alonzo Cole"
	// info.grade = 92.3
	// printStudentInfo(info)
	fmt.Println("/ PRINT TO SEE OUTPUT /")

	fmt.Println("--- Discount function ---")
	var s subscriber
	applyDiscount(defaultSub1)
	printInfo(defaultSub1)
	applyDiscount(&s)
	// fmt.Println(s.rate)

	var value pointerStruct
	value.myField = 3
	var pointer *pointerStruct = &value
	pointer.myField = 10
	fmt.Println(pointer.myField)

	fmt.Println("--- EXERCISE 2 ---")
	var fuses part2
	fuses.description = "FUSES"
	fuses.count = 5
	doublePart(&fuses)
	fmt.Println(fuses.description)
	fmt.Println(fuses.count)

	fmt.Println("--- Struct literals ---")
	myUser := user{name: "John", age: 25, job: "tacher"}
	fmt.Println("Name:", myUser.name)
	fmt.Println("Age:", myUser.age)
	fmt.Println("Job:", myUser.job)
}
