package main

import (
	"os"
	"fmt"
	"consumable-audit-cosign/src/data"
)

func main() {
	config := data.DefaultMockConfig()
	if err := data.GenerateMockData(config); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}