package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

func main() {
	fromUnit := flag.String("from", "", "the temperature unit to convert from")
	toUnit := flag.String("to", "", "the temperature unit to convert to")
	temperature := flag.Float64("temp", 0.0, "the temperature value to convert")
	flag.Parse()

	if *fromUnit == "" || *toUnit == "" {
		log.Fatal("both -from and -to must be provided")
	}

	endpoint, err := url.Parse("http://127.0.0.1:8000/convert")
	if err != nil {
		log.Fatal(err)
	}
	query := endpoint.Query()
	query.Set("from", *fromUnit)
	query.Set("to", *toUnit)
	query.Set("temp", fmt.Sprintf("%g", *temperature))
	endpoint.RawQuery = query.Encode()

	response, err := http.Get(endpoint.String())
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		body, readErr := io.ReadAll(response.Body)
		if readErr != nil {
			log.Fatal(readErr)
		}
		log.Fatalf("server returned %s: %s", response.Status, body)
	}

	if _, err := io.Copy(os.Stdout, response.Body); err != nil {
		log.Fatal(err)
	}
}
