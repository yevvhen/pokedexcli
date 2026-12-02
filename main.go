package main

import (
	"time"

	"github.com/yevvhen/pokedexcli/internal/pokeapi"
)

func main() {
	cfg := config{
		commandRegistry: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Displays the names of 20 location areas",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the names of 20 previous location areas",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Displays the names of Pokemons within specified location area",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Throwing a Pokeball at pokemon",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspect pokemon",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Open your Pokedex",
				callback:    commandPokedex,
			},
		},
		client:            *pokeapi.NewClient(time.Minute * 5),
		nextLocationAreas: "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		pokedex:           make(map[string]pokeapi.Pokemon),
	}
	startRepl(&cfg)
}
