package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type pokemonStatStats struct {
	Name string `json:"name"`
}

type pokemonStat struct {
	Stat     pokemonStatStats `json:"stat"`
	BaseStat int              `json:"base_stat"`
}

type pokemonTypesType struct {
	Name string `json:"name"`
}

type pokemonTypes struct {
	Type pokemonTypesType `json:"type"`
}

type Pokemon struct {
	Id             int            `json:"id"`
	Name           string         `json:"name"`
	BaseExperience int            `json:"base_experience"`
	Height         int            `json:"height"`
	Weight         int            `json:"weight"`
	Stats          []pokemonStat  `json:"stats"`
	Types          []pokemonTypes `json:"types"`
}

func (c *Client) FetchPokemon(endpoint string) (Pokemon, error) {
	data, ok := c.cache.Get(endpoint)
	if !ok {
		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return Pokemon{}, fmt.Errorf("error creating FetchPokemon request: %v", err)
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return Pokemon{}, fmt.Errorf("error making FetchPokemon request: %v", err)
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			return Pokemon{}, fmt.Errorf("error statusCode of FetchPokemon request: %v", err)
		}

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return Pokemon{}, fmt.Errorf("error reading FetchPokemon request: %v", err)
		}
	}

	var pokemon Pokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
		return pokemon, fmt.Errorf("error decoding FetchPokemon request: %v", err)
	}

	if !ok {
		c.cache.Add(endpoint, data)
	}

	return pokemon, nil
}
