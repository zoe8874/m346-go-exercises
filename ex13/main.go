package main

import "fmt"

type Student struct {
	FirstName string
	LastName  string
}

type Class struct {
	Name     string
	Students []Student
}

func main() {
	classA := Class{
		Name: "A",
		Students: []Student{
			{FirstName: "Anna", LastName: "Meier"},
			{FirstName: "Ben", LastName: "Müller"},
			{FirstName: "Clara", LastName: "Schmid"},
		},
	}
	classB := Class{
		Name: "B",
		Students: []Student{
			{FirstName: "David", LastName: "Keller"},
			{FirstName: "Eva", LastName: "Fischer"},
			{FirstName: "Finn", LastName: "Weber"},
		},
	}

	modules := map[int][]Class{
		346: {classA, classB},
		347: {classA},
		348: {classB},
	}

	fmt.Println("Klasse A:", classA)
	fmt.Println("Klasse B:", classB)
	fmt.Println("Module:", modules)
}
