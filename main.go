package main

import (
	"log"

	"github.com/lukashonok/teamwork-go-test/cmd"
)

func main() {
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
}
