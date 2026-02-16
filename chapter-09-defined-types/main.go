package main

import (
	"fmt"
)

// ------------------------------------------
// DEFINED TYPES
// ------------------------------------------

type Liters float64
type Gallons float64
type Milliliters float64

type Title string

type MyType string

type Number int

// func ToGallons(l Liters) Gallons {
// 	return Gallons(l * 0.264)
// }

// func ToLiters(g Gallons) Liters {
// 	return Liters(g * 3.785)
// }

func (l Liters) ToGallons() Gallons {
	return Gallons(l * 0.264)
}

func (l Milliliters) ToGallons() Gallons {
	return Gallons(l * 0.264)
}

func (g Gallons) ToLiters() Liters {
	return Liters(g * 3.785)
}

func (g Gallons) ToMilliliters() Milliliters {
	return Milliliters(g * 3785.41)
}

func (m MyType) sayHi() {
	fmt.Println("Hi from", m)
}

func (m MyType) MethodWithParams(number int, flag bool) {
	fmt.Println(m)
	fmt.Println(number)
	fmt.Println(flag)
}

func (m MyType) WithReturn() int {
	return len(m)
}

func (n *Number) Double() {
	*n *= 2
}

func (m *MyType) pointerMethod() {
	fmt.Println("Value with pointer reciever")
	fmt.Println(*m)
}

func main() {

	// var carFuel Gallons
	// var busFuel Liters
	// carFuel = Gallons(Liters(40.0) * 0.264)
	// busFuel = Liters(Gallons(63.0) * 3.785)
	// fmt.Printf("Gallons: %.1f Liters: %.1f\n", carFuel, busFuel)

	fmt.Println("--- Decimal operations ---")
	fmt.Println(Liters(1.2) + Liters(2.5))
	fmt.Println(Gallons(5.5) - Gallons(1.5))
	fmt.Println(Liters(2.2) / Liters(1.1))
	fmt.Println(Gallons(1.2) == Gallons(1.2))
	fmt.Println(Liters(1.2) < Liters(3.4))
	fmt.Println(Liters(1.2) > Liters(3.4))

	fmt.Println("--- String operations ---")
	fmt.Println(Title("Alien") == Title("Alien"))
	fmt.Println(Title("Alien") < Title("Zodiac"))
	fmt.Println(Title("Alien") > Title("Zodiac"))
	fmt.Println(Title("Alien") + "s")
	// fmt.Println(Title("Jaws 2") - "2")

	// carFuel2 := Gallons(1.2)
	// busFuel2 := Liters(4.5)
	// carFuel2 += ToGallons(Liters(40.0))
	// busFuel2 += ToLiters(Gallons(30.0))
	fmt.Println("// Liter to gallons //")
	soda := Liters(2)
	water := Liters(500)

	fmt.Printf("%.3f liters equals %.3f gallons\n", soda, soda.ToGallons())
	fmt.Printf("%.3f milliliters equals %.3f galons\n", water, water.ToGallons())

	fmt.Println("// Gallon to liters //")
	milk := Gallons(2)

	fmt.Printf("%.3f galons equals %.3f liters\n", milk, milk.ToLiters())
	fmt.Printf("%.3f galons equals %.3f milliliters\n", milk, milk.ToMilliliters())

	fmt.Println("--- Defining methods ----")
	value := MyType("China")
	value.sayHi()

	anotherValue := MyType("Hi👋")
	anotherValue.MethodWithParams(5, true)
	// MyType("Nigeria").sayHi()

	fmt.Println(MyType("book").WithReturn())

	fmt.Println("// with pointers 👆")
	number := Number(5)
	fmt.Println("Original number value", number)
	number.Double()
	fmt.Println("Number after double", number)

	pointerValue := MyType("a value")
	pointer := &pointerValue
	pointerValue.sayHi()
	pointerValue.pointerMethod()
	pointer.sayHi()
	pointer.pointerMethod()

}
