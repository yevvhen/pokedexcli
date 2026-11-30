package main

import (
	"fmt"
)

func commandHelp() error {
	commandRegistry := getCommandRegistry()
	if commandRegistry == nil {
		return fmt.Errorf("commandRegistry is empty")
	}
	fmt.Println("Welcome to the Pokedex!")

	fmt.Println("Usage:\n")
	for command, spec := range commandRegistry {
		fmt.Printf("%s: %s\n", command, spec.description)
	}
	return nil
}
