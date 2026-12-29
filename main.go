package main

import (
	"log"

	"aiweb/engine"
)

func main() {
	if err := engine.Run(); err != nil {
		log.Fatal(err)
	}
}
