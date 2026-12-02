package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type locationAreaShorten struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type locationAreas struct {
	Count    int                   `json:"count"`
	Next     string                `json:"next"`
	Previous string                `json:"previous"`
	Results  []locationAreaShorten `json:"results"`
}

func (c *Client) FetchLocationAreas(endpoint string) (locationAreas, error) {
	data, ok := c.cache.Get(endpoint)
	if !ok {
		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return locationAreas{}, fmt.Errorf("error creating FetchLocationAreas request: %v", err)
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return locationAreas{}, fmt.Errorf("error making FetchLocationAreas request: %v", err)
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			return locationAreas{}, fmt.Errorf("error statusCode of FetchLocationAreas request: %v", err)
		}

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return locationAreas{}, fmt.Errorf("error reading FetchLocationAreas request: %v", err)
		}
	}

	var locationAreas locationAreas
	if err := json.Unmarshal(data, &locationAreas); err != nil {
		return locationAreas, fmt.Errorf("error decoding FetchLocationAreas request: %v", err)
	}

	if !ok {
		c.cache.Add(endpoint, data)
	}

	return locationAreas, nil
}
