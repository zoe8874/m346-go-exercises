package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func handleFizzBuzz(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || limit < 0 {
		http.Error(w, "n must be a non-negative integer", http.StatusBadRequest)
		return
	}

	for number := 1; number <= limit; number++ {
		switch {
		case number%15 == 0:
			fmt.Fprintln(w, "FizzBuzz")
		case number%3 == 0:
			fmt.Fprintln(w, "Fizz")
		case number%5 == 0:
			fmt.Fprintln(w, "Buzz")
		default:
			fmt.Fprintln(w, number)
		}
	}
}

func main() {
	http.HandleFunc("GET /fizzbuzz/{n}", handleFizzBuzz)
	log.Fatal(http.ListenAndServe("localhost:1900", nil))
}
