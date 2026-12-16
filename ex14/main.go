package main

import (
	"errors"
	"fmt"
)

func computeGrade(gotPoints, maxPoints float64) (float64, error) {
	if maxPoints <= 0 {
		return 0, errors.New("maxPoints must be greater than zero")
	}
	if gotPoints < 0 {
		return 0, errors.New("gotPoints must not be negative")
	}
	if gotPoints > maxPoints {
		return 0, errors.New("gotPoints must not exceed maxPoints")
	}

	return gotPoints/maxPoints*5 + 1, nil
}

func main() {
	grade, err := computeGrade(17.5, 28.0) // 4.125
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(grade)

	grade, err = computeGrade(0, 20) // 1
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(grade)

	grade, err = computeGrade(20, 20) // 6
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(grade)

	if _, err := computeGrade(30, 28); err != nil {
		fmt.Println("Invalid points:", err)
	}
}
