package main

import (
	"fmt"
)

func commandHelp(cfg *config, _ ...string) error {
	if cfg == nil {
		return fmt.Errorf("config is empty")
	}
	if cfg.commandRegistry == nil {
		return fmt.Errorf("commandRegistry is empty")
	}
	fmt.Println("Welcome to the Pokedex!")

	fmt.Print("Usage:\n\n")
	for command, spec := range cfg.commandRegistry {
		fmt.Printf("%s: %s\n", command, spec.description)
	}
	return nil
}
