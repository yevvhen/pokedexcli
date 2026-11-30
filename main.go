package main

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
		},
		nextLocationAreas: "https://pokeapi.co/api/v2/location-area/",
	}
	startRepl(&cfg)
}
