package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a pokemon name")
	}

	name := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}

	//  simple catch logic
	// higher base_experience = harder to catch
	chance := rand.Intn(pokemon.BaseExperience + 50)

	if chance < 40 {
		fmt.Printf("%s was caught!\n", name)

		// store in pokedex
		cfg.pokedex[name] = pokemon

	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}
