package main

import "fmt"

type Celsius float64
type Fahrenheit float64

func convertCelsiusToFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
}

func convertFahrenheitToCelsius(fahrenheit float64) float64 {
	return (fahrenheit - 32) * 5 / 9
}

func (c Celsius) ConvertToFahrenheit() Fahrenheit {
	return Fahrenheit(convertCelsiusToFahrenheit(float64(c)))
}

func (f Fahrenheit) ConvertToCelsius() Celsius {
	return Celsius(convertFahrenheitToCelsius(float64(f)))
}

func main() {
	fahrenheit0 := convertCelsiusToFahrenheit(0)     // 32
	fahrenheit100 := convertCelsiusToFahrenheit(100) // 212
	fahrenheit23 := convertCelsiusToFahrenheit(23)   // 73.4
	fmt.Println(fahrenheit0, fahrenheit100, fahrenheit23)

	fmt.Println(convertFahrenheitToCelsius(fahrenheit0))   // 0
	fmt.Println(convertFahrenheitToCelsius(fahrenheit100)) // 100
	fmt.Println(convertFahrenheitToCelsius(fahrenheit23))  // approximately 23

	cozy := Celsius(23)
	cold := Fahrenheit(15.3)
	fmt.Println(cozy.ConvertToFahrenheit())                    // 73.4
	fmt.Println(cold.ConvertToCelsius())                       // -9.277777777777779
	fmt.Println(cozy.ConvertToFahrenheit().ConvertToCelsius()) // approximately 23
}
