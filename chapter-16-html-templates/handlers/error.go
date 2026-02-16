package handlers

import "log"

// check calls log. Fatal on any non-nil error.
func Check(err error) {
	if err != nil { // Most of the time the value will be nil, but if not...
		log.Fatal(err) // ...output the error and exit the program.
	}
}
