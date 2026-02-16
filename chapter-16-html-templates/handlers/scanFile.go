package handlers

import (
	"bufio"
	"os"
)

// Reads and return a signatures from a file.
func GetStrings(fileName string) []string {
	var lines []string
	file, err := os.Open(fileName)
	if os.IsNotExist(err) {
		return nil
	}
	Check(err)
	defer file.Close() // close the file when done
	scanner := bufio.NewScanner(file)

	for scanner.Scan() { // for each line of the file...
		lines = append(lines, scanner.Text()) // ...append it's text to slice
	}
	Check(scanner.Err()) // report any error encountered while scanning
	return lines
}
