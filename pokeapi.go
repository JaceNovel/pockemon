package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type PokeClient struct {
	http *http.Client
}

func newPokeClient(timeout time.Duration) *PokeClient {
	return &PokeClient{
		http: &http.Client{Timeout: timeout},
	}
}

type pokeAPIResponse struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Sprites struct {
		FrontDefault string `json:"front_default"`
	} `json:"sprites"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func (c *PokeClient) GetPokemon(id int) (Pokemon, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%d", id)
	resp, err := c.http.Get(url)
	if err != nil {
		return Pokemon{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Pokemon{}, fmt.Errorf("pokeapi status %d", resp.StatusCode)
	}

	var data pokeAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Pokemon{}, err
	}

	var types []string
	for _, t := range data.Types {
		types = append(types, t.Type.Name)
	}

	p := Pokemon{
		ID:       data.ID,
		Name:     capitalize(data.Name),
		Types:    types,
		ImageURL: data.Sprites.FrontDefault,
	}
	return p, nil
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
