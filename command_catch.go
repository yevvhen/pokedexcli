package main

import (
	"fmt"
	"math/rand/v2"
)

func commandCatch(cfg *config, args ...string) error {
	if cfg == nil {
		return fmt.Errorf("config is empty")
	}
	if len(args) != 1 {
		return fmt.Errorf("you must provide a pokemon name")
	}

	endpoint := "https://pokeapi.co/api/v2/pokemon/" + args[0]
	pokemon, err := cfg.client.FetchPokemon(endpoint)
	if err != nil {
		return err
	}

	catchRate := (635 - float64(pokemon.BaseExperience)) / 635
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	if rand.Float64() < catchRate {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		fmt.Print("You may now inspect it with the inspect command.\n")
		cfg.pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
	return nil
}
