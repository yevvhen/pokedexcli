package main

import (
	"fmt"
)

func commandPokedex(cfg *config, _ ...string) error {
	if cfg == nil {
		return fmt.Errorf("config is empty")
	}

	if len(cfg.pokedex) == 0 {
		fmt.Print("Your Pokedex is empty\n")
	} else {
		fmt.Print("Your Pokedex:\n")
		for pokemonName, _ := range cfg.pokedex {
			fmt.Printf(" - %v\n", pokemonName)
		}
	}

	return nil
}
