package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type locationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type locationAreas struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []locationArea `json:"results"`
}

func FetchLocationAreas(endpoint string) (locationAreas, error) {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return locationAreas{}, fmt.Errorf("error creating commandMap request: %v", err)
	}

	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return locationAreas{}, fmt.Errorf("error making commandMap request: %v", err)
	}

	decoder := json.NewDecoder(res.Body)
	var locationAreas locationAreas
	if err = decoder.Decode(&locationAreas); err != nil {
		return locationAreas, fmt.Errorf("error decoding commandMap request: %v", err)
	}

	return locationAreas, nil
}
