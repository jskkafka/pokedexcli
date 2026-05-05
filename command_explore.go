package main

import "fmt"

func commandExplore(cfg *config, args []string) error {

	if len(args) == 0 {
		return fmt.Errorf("you must provide a location area")
	}

	locationName := args[0]

	fmt.Printf("Exploring %s...\n", locationName)


	location, err := cfg.pokeapiClient.GetLocationArea(locationName)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, p := range location.PokemonEncounters {
		fmt.Printf(" - %s\n", p.Pokemon.Name)
	}

	return nil
}
