package main

import (
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if cfg == nil {
		return fmt.Errorf("config is empty")
	}
	if len(args) != 1 {
		return fmt.Errorf("you must provide a location name")
	}

	endpoint := "https://pokeapi.co/api/v2/location-area/" + args[0]
	locationArea, err := cfg.client.FetchPokemonsWithinLocationArea(endpoint)
	if err != nil {
		return err
	}
	for _, pokemonEncounter := range locationArea.PokemonEncounters {
		fmt.Println(pokemonEncounter.Pokemon.Name)
	}
	return nil
}
