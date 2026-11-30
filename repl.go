package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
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
		fmt.Printf("Your command was: %s\n", inputs[0])
	}
}

func cleanInput(text string) []string {
	split := strings.Fields(strings.ToLower(text))
	return split
}
