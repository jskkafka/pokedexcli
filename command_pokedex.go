package main

import "fmt"

func commandPokedex(cfg *config, args []string) error {
	fmt.Println("Your Pokedex:")

	// if empty, still print header (matches expected behavior)
	if len(cfg.pokedex) == 0 {
		return nil
	}

	//  iterate over map
	for name := range cfg.pokedex {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}
