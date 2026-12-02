package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type locationAreaPokemonEncounterPokemon struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type locationAreaPokemonEncounter struct {
	Pokemon locationAreaPokemonEncounterPokemon `json:"pokemon"`
}

type locationArea struct {
	Id                int                            `json:"id"`
	Name              string                         `json:"name"`
	PokemonEncounters []locationAreaPokemonEncounter `json:"pokemon_encounters"`
}

func (c *Client) FetchPokemonsWithinLocationArea(endpoint string) (locationArea, error) {
	data, ok := c.cache.Get(endpoint)
	if !ok {
		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return locationArea{}, fmt.Errorf("error creating FetchPokemonsWithinLocationArea request: %v", err)
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return locationArea{}, fmt.Errorf("error making FetchPokemonsWithinLocationArea request: %v", err)
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			return locationArea{}, fmt.Errorf("error statusCode of FetchPokemonsWithinLocationArea request: %v", err)
		}

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return locationArea{}, fmt.Errorf("error reading FetchPokemonsWithinLocationArea request: %v", err)
		}
	}

	var locationArea locationArea
	if err := json.Unmarshal(data, &locationArea); err != nil {
		return locationArea, fmt.Errorf("error decoding FetchPokemonsWithinLocationArea request: %v", err)
	}

	if !ok {
		c.cache.Add(endpoint, data)
	}

	return locationArea, nil
}
