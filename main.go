package main

import (
	"log"

	"github.com/lukashonok/teamwork-go-test/cmd"
)

func main() {
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}

	// TODO: Read in the data from the CSV file. Handle any errors. Sort the
	// data. Output the data to the terminal or to a file. Handle any errors.
}
