package main

import (
	"fmt"
)

func commandMapb(cfg *config, _ ...string) error {
	if cfg == nil {
		return fmt.Errorf("config is empty")
	}

	endpoint := cfg.prevLocationAreas
	if endpoint == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	locationAreas, err := cfg.client.FetchLocationAreas(endpoint)
	if err != nil {
		return err
	}
	cfg.prevLocationAreas = locationAreas.Previous
	cfg.nextLocationAreas = locationAreas.Next

	for _, locationArea := range locationAreas.Results {
		fmt.Println(locationArea.Name)
	}
	return nil
}
