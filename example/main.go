package main

import (
	"fmt"
	"time"

	"github.com/elliota43/simplebar"
)

func main() {
	fmt.Println("--- Starting Debugging Session ---")

	total := 50

	bar := simplebar.New(total,
		simplebar.WithWidth(30),
		simplebar.WithPrefix("DEBUG: "),
		simplebar.WithGraphChars("█", "▒", "░"),
	)

	for i := 0; i < total; i++ {
		time.Sleep(200 * time.Millisecond)

		bar.Add(1)
	}

	bar.Finish()
	fmt.Println("\n --- Debug Session Complete ---")
}
