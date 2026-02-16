package main

import (
	"fmt"
	"head-first-go/chapter-11-interfaces/exercise"
	"head-first-go/chapter-11-interfaces/gadget"
	"head-first-go/chapter-11-interfaces/mypkg"
	"log"
)

// ------------------------------------------
// INTERCACES
// ------------------------------------------

type Whistle string

func (w Whistle) MakeSound() {
	fmt.Println("Tweet!")
}

type Horn string

func (h Horn) MakeSound() {
	fmt.Println("Honk!")
}

type Robot string

func (r Robot) MakeSound() {
	fmt.Println("Beep Boop")
}

func (r Robot) Walk() {
	fmt.Println("Powering legs")
}

// Noise maker interface definition here
type NoiseMaker interface {
	MakeSound()
}

func play(n NoiseMaker) {
	n.MakeSound()
}

type Fan string

func (f Fan) TurnOn() error {
	fmt.Println("Spining")
	return nil
}

func (f Fan) TurnOff() {
	fmt.Println("Turned off in FanType")
}

type Coffepot string

func (c Coffepot) TurnOn() error {
	fmt.Println("Powering up")
	return nil
}

func (c Coffepot) Brew() {
	fmt.Println("Heating up")
}
func (c Coffepot) TurnOff() {
	fmt.Println("Turned off in CoffeType")
}

// Appliance interface definition here
type Appliance interface {
	TurnOn() error
	TurnOff()
}

// Tape player/recorder interface definition here
type Player interface {
	Play(string)
	Stop()
}

func PlayList(device Player, songs []string) {
	for _, song := range songs {
		device.Play(song)
	}
	device.Stop()
}

func TryOut(player Player) {
	player.Play("Test Track")
	player.Stop()
	recorder, ok := player.(gadget.TapeRecorder)
	if ok {
		recorder.Record()
	}
}

// Custom error types interface
type OverHeatError float64

func (o OverHeatError) Error() string {
	return fmt.Sprintf("Overheating by %.2f\n degrees!", o)
}

func CheckTemperature(actual float64, safe float64) error {
	excess := actual - safe
	if excess > 0 {
		return OverHeatError(excess)
	}
	return nil
}

type ValidateNameError string

func (n ValidateNameError) Error() string {
	return fmt.Sprintf("Name: %#v is not a valid name", string(n))
}

func Name(name string) error {
	if len(name) < 3 {
		return ValidateNameError(name)
	}
	fmt.Println(name)
	return nil
}

// The empty interface
func AcceptingAnything(thing interface{}) {
	fmt.Println(thing)
}

func main() {
	var value mypkg.MyInterface
	value = mypkg.MyType(5)
	value.MethodWithoutParameters()
	value.MethodWithParameters(123.3)
	fmt.Println(value.MethodWithReturnValue())

	fmt.Println("--- Noise Maker Definition ----")
	var toy NoiseMaker
	toy = Whistle("Toyco Canary")
	toy.MakeSound()
	toy = Horn("Toyco Blaster")
	toy.MakeSound()

	fmt.Println("// called through function param")
	play(Whistle("Toyco Canary"))
	play(Whistle("Toyco Blaster"))
	play(Robot("Beep Boop"))

	fmt.Println("--- Appliance Definition ----")
	var device Appliance
	device = Fan("Windco Breeze")
	err := device.TurnOn()
	if err != nil {
		log.Fatal(err)
	}
	device.TurnOff()
	device = Coffepot("LuxBrew")
	err = device.TurnOn()
	device.TurnOff()

	fmt.Println("--- Tape Player/Recorder  ----")
	mixtape := []string{"Jessie's Girl", "Whip it", "9 to 5"}
	var player Player = gadget.TapePlayer{}
	PlayList(player, mixtape)
	player = gadget.TapeRecorder{}
	PlayList(player, mixtape)

	fmt.Println("--- Asserting values  ----")
	TryOut(gadget.TapeRecorder{})
	TryOut(gadget.TapePlayer{})

	fmt.Println("--- Exercise  ----")
	exercise.TryVehicle(exercise.Truck("Mercedes Cle 53 // AMG"))

	fmt.Println("--- Error types  ----")
	// var errTemp error = CheckTemperature(121.379, 100.00)
	// if errTemp != nil {
	// 	log.Fatal(errTemp)
	// }

	errName := Name("john doe")
	if errName != nil {
		log.Fatal(errName)
	}

	fmt.Println("--- The empty interface ---")
	AcceptingAnything(3.1415)
	AcceptingAnything("A string")
	AcceptingAnything(true)

}
