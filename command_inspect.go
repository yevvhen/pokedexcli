package main

import (
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if cfg == nil {
		return fmt.Errorf("config is empty")
	}
	if len(args) != 1 {
		return fmt.Errorf("you must provide a pokemon name")
	}

	pokemon, ok := cfg.pokedex[args[0]]
	if !ok {
		fmt.Print("you have not caught that pokemon\n")
	} else {
		fmt.Printf("Height: %v\n", pokemon.Height)
		fmt.Printf("Weight: %v\n", pokemon.Weight)
		fmt.Print("Stats:\n")
		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Print("Types:\n")
		for _, t := range pokemon.Types {
			fmt.Printf("  - %v\n", t.Type.Name)
		}
	}

	return nil
}
