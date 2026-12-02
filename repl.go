package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/yevvhen/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	commandRegistry   map[string]cliCommand
	client            pokeapi.Client
	nextLocationAreas string
	prevLocationAreas string
	pokedex           map[string]pokeapi.Pokemon
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Printf("Invalid input: %s\n", err)
			}
			break
		}

		userMessage := scanner.Text()
		if err := scanner.Err(); err != nil {
			fmt.Printf("Invalid input: %s", err)
		}

		inputs := cleanInput(userMessage)
		if len(inputs) == 0 {
			continue
		}

		command, ok := cfg.commandRegistry[inputs[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg, inputs[1:]...); err != nil {
			fmt.Printf("error: %v\n", err)
		}
	}
}

func cleanInput(text string) []string {
	split := strings.Fields(strings.ToLower(text))
	return split
}
