package main

import (
	"fmt"
	"os"
)

func commandExit(cfg *config, _ ...string) error {
	if cfg == nil {
		return fmt.Errorf("config is empty")
	}
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
