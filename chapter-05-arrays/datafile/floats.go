// Package data allows reading data samples from a file
package datafile

import (
	"bufio"
	"os"
	"strconv"
)

// Getfloat reads a float64 from each line of a file.
func GetFloats(fileName string) ([]float64, error) {
	var numbers []float64
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		number, err := strconv.ParseFloat(scanner.Text(), 64)

		if err != nil {
			return nil, err
		}
		numbers = append(numbers, number)
	}
	err = file.Close() // close the file when operation is complete

	if err != nil {
		return nil, err
	}
	if scanner.Err() != nil {
		return nil, scanner.Err()
	}

	return numbers, nil
}
