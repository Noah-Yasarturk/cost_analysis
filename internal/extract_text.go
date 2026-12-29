package internal

import (
	"fmt"
	"os"
)

const DATA_DIR = "./_data"

func ExtractAllStatements() error {
	fmt.Println("Extracting all contents in " + DATA_DIR)
	dirContents, err := os.ReadDir(DATA_DIR)
	if err != nil {
		return fmt.Errorf("could not extract all statements: %v", err)
	}
	for _, dirEntry := range dirContents {
		fmt.Println("Reading " + dirEntry.Name())
		break
	}
	return nil
}
