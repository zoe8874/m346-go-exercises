package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func convertTemperature(value float64, from, to string) (float64, bool) {
	var celsius float64

	switch from {
	case "C":
		celsius = value
	case "F":
		celsius = (value - 32) * 5 / 9
	case "K":
		celsius = value - 273.15
	default:
		return 0, false
	}

	switch to {
	case "C":
		return celsius, true
	case "F":
		return celsius*9/5 + 32, true
	case "K":
		return celsius + 273.15, true
	default:
		return 0, false
	}
}

func handleHello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, HTTP!")
}

func handleConvert(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	value, err := strconv.ParseFloat(query.Get("temp"), 64)
	if err != nil {
		http.Error(w, "temp must be a number", http.StatusBadRequest)
		return
	}

	from, to := query.Get("from"), query.Get("to")
	converted, ok := convertTemperature(value, from, to)
	if !ok {
		http.Error(w, "from and to must be C, F, or K", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "%s %s\n", strconv.FormatFloat(converted, 'f', -1, 64), to)
}

func main() {
	http.HandleFunc("/convert", handleConvert)
	http.HandleFunc("/", handleHello)
	log.Fatal(http.ListenAndServe("127.0.0.1:8000", nil))
}
