package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for _, value := range cfg.caught {
		fmt.Printf(" - %s\n", value.Name)
	}

	return nil
}
