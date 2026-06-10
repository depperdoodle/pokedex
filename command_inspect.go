package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	value, ok := cfg.caught[name]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}
	fmt.Println("Name:" + value.Name)
	fmt.Println("Height:", value.Height)
	fmt.Println("Weight:", value.Weight)
	fmt.Println("Stats:")
	for _, stat := range value.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typeInfo := range value.Types {
		fmt.Println("  -", typeInfo.Type.Name)
	}
	return nil
}
