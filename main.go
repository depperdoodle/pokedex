package main

import (
	"time"

	"github.com/bootdotdev/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		pokeapiClient: pokeClient,
		caught:        make(map[string]pokeapi.Pokemon),
	}

	startRepl(cfg)
}
