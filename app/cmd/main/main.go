package main

import (
	"cost_analysis/internal"
	"fmt"
)

func main() {
	fmt.Println("Serving app...")
	err := internal.ExtractAllStatements()
	if err != nil {
		fmt.Printf("App errored: %v", err)
	} else {
		fmt.Println("App exited gracefully.")

	}
}
