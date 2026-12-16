package main

import (
	"fmt"
	"math"
)

func computeDiscriminant(a, b, c float64) float64 {
	return math.Pow(b, 2) - 4*a*c
}

func computeQuadraticFormula(a, b, c float64) []float64 {
	discriminant := computeDiscriminant(a, b, c)
	if discriminant < 0 {
		return []float64{}
	}

	root := math.Sqrt(discriminant)
	x1 := (-b + root) / (2 * a)
	if discriminant == 0 {
		return []float64{x1}
	}

	x2 := (-b - root) / (2 * a)
	return []float64{x1, x2}
}

func main() {
	fmt.Println(computeDiscriminant(3, 4, 1)) // 4
	fmt.Println(computeDiscriminant(2, 4, 2)) // 0
	fmt.Println(computeDiscriminant(3, 4, 2)) // -8

	fmt.Println(computeQuadraticFormula(3, 4, 1)) // [-0.3333333333333333 -1]
	fmt.Println(computeQuadraticFormula(2, 4, 2)) // [-1]
	fmt.Println(computeQuadraticFormula(3, 4, 2)) // []
}
