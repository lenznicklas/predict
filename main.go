package main

import (
	"fmt"
	"log"
	"predict/data"
)

func main() {
	seasons, err := data.LoadAllCSVs()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nLoaded %d seasons\n", len(seasons))
}
