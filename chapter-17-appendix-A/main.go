package main

import (
	"fmt"
	"head-first-go/chapter-16-html-templates/handlers"
	"os"
)

// ------------------------------------------
// UNDERSTANDING (os.OpenFile) FUNCTION
// ------------------------------------------

func main() {
	options := os.O_WRONLY | os.O_APPEND | os.O_CREATE
	file, err := os.OpenFile("aardvark.txt", options, os.FileMode(0600))
	handlers.Check(err)
	// _, err = file.Write([]byte("Amazing\n"))
	handlers.Check(err)
	err = file.Close()
	handlers.Check(err)

	// fmt.Println(os.FileMode(0700))
	// fmt.Println(os.FileMode(0070))
	// fmt.Println(os.FileMode(0007))
	// BinaryNotation()

	octalNotation()
}

func BinaryNotation() {
	fmt.Println("--- Binary Notation ---")

	fmt.Printf("%3d: %08b\n", 0, 0)
	fmt.Printf("%3d: %08b\n", 1, 1)
	fmt.Printf("%3d: %08b\n", 2, 2)
	fmt.Printf("%3d: %08b\n", 3, 3)
	fmt.Printf("%3d: %08b\n", 4, 4)
	fmt.Printf("%3d: %08b\n", 5, 5)
	fmt.Printf("%3d: %08b\n", 6, 6)
	fmt.Printf("%3d: %08b\n", 7, 7)
	fmt.Printf("%3d: %08b\n", 8, 8)
	fmt.Printf("%3d: %08b\n", 16, 16)
	fmt.Printf("%3d: %08b\n", 32, 32)
	fmt.Printf("%3d: %08b\n", 64, 64)
	fmt.Printf("%3d: %08b\n", 128, 128)

	fmt.Println("--- Bitwise operators ---")
	fmt.Println("# bitwise AND (&) #")
	fmt.Printf("%08b\n", 170)
	fmt.Printf("%08b\n", 15)
	fmt.Printf("%08b\n", 170&15)

	fmt.Println("--- Bitwise operators ---")
	fmt.Println("# bitwise OR (|) #")
	fmt.Printf("%08b\n", 170)
	fmt.Printf("%08b\n", 15)
	fmt.Printf("%08b\n", 170|15)

	fmt.Println("---val---")
	fmt.Printf("%016b\n", os.O_RDONLY)
	fmt.Printf("%016b\n", os.O_WRONLY)
	fmt.Printf("%016b\n", os.O_RDWR)
	fmt.Printf("%016b\n", os.O_CREATE)
	fmt.Printf("%016b\n", os.O_APPEND)
}

func octalNotation() {
	/* Any series of digits preceded by a 0 will be treated
	as an octal number */
	// for i := 0; i < 19; i++ {
	// 	fmt.Printf("%3d: %04o\n", i, i)
	// }

	/* A signle digit of octal notation can represent 3 bits in binary */
	/*
		Three bits is also the exact amount of data needed to store the permissions
		for one user class (“user,” “group,” or “other”). Any combination of
		permissions you need for a user class can be represented using one octal
		digit!
	*/
	// Octal is a base-8 numbering system

	fmt.Printf("%09b %s\n", 0000, os.FileMode(0000))
	fmt.Printf("%09b %s\n", 0111, os.FileMode(0111))
	fmt.Printf("%09b %s\n", 0222, os.FileMode(0222))
	fmt.Printf("%09b %s\n", 0333, os.FileMode(0333))
	fmt.Printf("%09b %s\n", 0444, os.FileMode(0444))
	fmt.Printf("%09b %s\n", 0555, os.FileMode(0555))
	fmt.Printf("%09b %s\n", 0666, os.FileMode(0666))
	fmt.Printf("%09b %s\n", 0777, os.FileMode(0777))
}
