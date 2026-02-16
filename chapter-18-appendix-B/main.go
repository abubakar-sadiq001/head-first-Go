package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
	"unicode/utf8"
)

// ------------------------------------------
// LEFT OVERS
// ------------------------------------------

func saveString(fileName string, str string) error {
	err := os.WriteFile(fileName, []byte(str), 0600)
	return err
}

func awardPrize() {
	switch rand.Intn(3) + 1 {
	case 1:
		fmt.Println("You win a cruise!")
	case 2:
		fmt.Println("You win a car!")
	case 3:
		fmt.Println("You win a goat!")
	default: // if the result is none of the above, then panic
		panic("invalid door number")
	}
}

func runes() {
	/* Working with partial strings safely means converting the string to
	runes, not bytes.

	Previously in the book, we’ve had to convert strings to slices of bytes so we
	could write them to an HTTP response or to the terminal. This works fine,
	as long as you make sure to write all the bytes in the resulting slice. But if
	you try to work with just part of the bytes, you’re asking for trouble. */

	asciiString := "ABCDE"
	utf8String := "АБВГД"

	/* asciiBytes := []byte(asciiString)
	utf8Bytes := []byte(utf8String)
	asciiBytesPartial := asciiBytes[3:]
	utf8BytesPartial := utf8Bytes[3:]
	fmt.Println(string(asciiBytesPartial))
	fmt.Println(string(utf8BytesPartial)) */

	asciiRunes := []rune(asciiString)
	utf8Runes := []rune(utf8String)
	asciiRunesPartial := asciiRunes[3:]
	utf8RunesPartial := utf8Runes[3:]
	fmt.Println(string(asciiRunesPartial))
	fmt.Println(string(utf8RunesPartial))

	fmt.Println("# bytes length #")
	fmt.Println(len(asciiString))
	fmt.Println(len(utf8String))

	fmt.Println("# strings length #")
	fmt.Println(utf8.RuneCountInString(asciiString)) // This function will return the correct number of characters, regardless of the number of bytesused to store each one.
	fmt.Println(utf8.RuneCountInString(utf8String))

	// fmt.Println("--- strs ---")
	// s := "cafe"
	// fmt.Println(len(s))
	// // fmt.Printf("%x \n", "\xbd\xb2=\xbc ⌘")
	for position, currentRune := range asciiString {
		fmt.Printf("%d: %s\n", position, string(currentRune))
	}
	for position, currentRune := range utf8String {
		fmt.Printf("%d: %s\n", position, string(currentRune))
	}
	// fmt.Println('😉')
}

func main() {
	/* Similar to for loops, Go allows you to add an initialization statement
	before the condition in if statements. Initialization statements are usually
	used to initialize one or more variables for use within the if block. */

	// if err := saveString("english.txt", "Hello!"); err != nil {
	// 	log.Fatal(err)
	// }
	// if err := saveString("spanish.txt", "Hola!"); err != nil {
	// 	log.Fatal(err)
	// }

	fmt.Println("--- The switch statement ---")
	// awardPrize()

	fmt.Println("--- More about runes ---")
	// runes()

	fmt.Println("--- Buffered channels ---")
	/* When creating a channel, you can make a buffered channel by passing a
	second argument to make with the number of values the channel should be
	able to hold in its buffer.
	*/
	fmt.Println(time.Now())
	channel := make(chan string, 3)
	go sendLetters(channel)
	fmt.Println(<-channel, time.Now())
	fmt.Println(<-channel, time.Now())
	fmt.Println(<-channel, time.Now())
	fmt.Println(<-channel, time.Now())
	fmt.Println(time.Now())

}

func sendLetters(channel chan string) {
	time.Sleep(1 * time.Second)
	channel <- "a"
	time.Sleep(1 * time.Second)
	channel <- "b"
	time.Sleep(1 * time.Second)
	channel <- "c"
	time.Sleep(1 * time.Second)
	channel <- "d"

}
