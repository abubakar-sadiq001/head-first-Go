package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/abubakar-sadiq001/keyboard-package"
)

// ------------------------------------------
// A NUMBER GUESSING GAME THAT CHALLENGE PLAYERS TO GUESS A RANDOM NUMBER
// ------------------------------------------

func main() {
	seconds := time.Now().Unix()
	rand.NewSource(seconds)
	target := rand.Intn(100) + 1
	fmt.Println("I've chosen a random number between 1 and 100.")
	fmt.Println("Can you guess it ?")

	success := false

	for guesses := 0; guesses < 10; guesses++ {
		fmt.Println("You have", 10-guesses, "guesses left")

		fmt.Print("Make a guess: ")
		inp, err := keyboard.GetFloat()
		// reader := bufio.NewReader(os.Stdin)
		// input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		guess := int(inp)

		if guess < target {
			fmt.Println("Oops. Your guess was LOW,")
		} else if guess > target {
			fmt.Println("Oops. Your guess was HIGH.")
		} else {
			success = true
			fmt.Println("Good job! You guessed it!")
			break

		}

	}
	if !success {
		fmt.Println("Sorry, you didn't guess my number. it was:", target)
	}
}
