package main

import "strings"

func cleanInput(text string) []string {
	split := strings.Fields(strings.ToLower(text))
	return split
}
