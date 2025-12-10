package repl

import (
	"fmt"
	"os"
	"Pokedex/pokeapi"
	"math/rand"
)



// cliCommand struct defines the structure for a REPL command
type cliCommand struct {
	name        string
	description string
	Callback    func(*Config, []string) error
}

type Config struct {
    NextLocationAreaURL     *string // Pointer for nullable string
    PreviousLocationAreaURL *string
	Pokedex map[string]pokeapi.PokemonInspect
}


// Global pokeapi client instance
var client = pokeapi.NewClient()

// GetCommands creates and returns the map (registry) of available commands
func GetCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			Callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displays the next 20 location areas",
			Callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas",
			Callback:    commandMapb,
		},
		"explore": {
			name:        "explore <location_area_name>",
			description: "Explore a specific location area to find Pokemon",
			Callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Attempt to catch a specific Pokemon",
			Callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Inspect details of a specific Pokemon",
			Callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught Pokemon",
			Callback:    commandPokedex,
		},
	}
}

// --------------------------------------------------------------------------
// Command Callbacks (must be exported/public for now, or defined inside repl.go)
// For simplicity in this structure, we'll keep them private to the repl package
// and accessible only via the GetCommands map.

func commandExit(cfg *Config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0) // Immediately exits the program with status code 0
	return nil
}

func commandHelp(cfg *Config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	// Dynamically generate usage section from the registry
	commands := GetCommands()
	for _, cmd := range commands {
		// Use fmt.Printf for nice formatting
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandMap(cfg *Config, args []string) error {
	res, err := client.ListLocationAreas(cfg.NextLocationAreaURL)
	if err != nil {
		return err
	}

	for _, area := range res.Results {
		fmt.Println(area.Name)
	}

	cfg.NextLocationAreaURL = res.Next
	cfg.PreviousLocationAreaURL = res.Previous
	
	return nil
}

func commandMapb(cfg *Config, args []string) error {
	if cfg.PreviousLocationAreaURL == nil {
		fmt.Println("You're on the first page.")
		return nil
	}

	res, err := client.ListLocationAreas(cfg.PreviousLocationAreaURL)
	if err != nil {
		return err
	}

	for _, area := range res.Results {
		fmt.Println(area.Name)
	}

	cfg.NextLocationAreaURL = res.Next
	cfg.PreviousLocationAreaURL = res.Previous

	return nil
}

func commandExplore(cfg *Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a location area name to explore")
	}
	location := args[0]
	res, err := client.ExploreLocationArea(location)

	if err != nil {
		return err
	}

	fmt.Printf("Exploring: %s\n", location)
	fmt.Println("Found Pokemon:")

	for _, p := range res.PokemonEncounters {
		fmt.Printf("- %s\n", p.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name to catch")
	}

	pokemonName := args[0]
	pokemon, err := client.GetPokemonDetails(pokemonName)
	if err != nil {
		return err
	}

	base_experience := pokemon.BaseExperience
	catch_chance := 50 + (base_experience / 10) // Simplified catch chance formula
	
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	randValue := rand.Intn(100) + 1 // Random value between 1 and 100
	if randValue <= catch_chance {
		fmt.Printf("%s was caught!\n", pokemonName)
		cfg.Pokedex[pokemonName] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func commandInspect(cfg *Config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must provide a Pokemon name to inspect (usage: inspect <pokemon_name>)")
	}

	pokemonName := args[0]

	// 1. Lookup the Pokemon in the Pokedex map
	pokemon, ok := cfg.Pokedex[pokemonName]

	if !ok {
		// 2. Handle the case where the Pokemon has not been caught
		fmt.Printf("You have not caught %s yet.\n", pokemonName)
		return nil
	}

	// 3. Print the detailed information for the caught Pokemon

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	// Print Stats
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		// Example output format: -hp: 40
		// Note: The stat name is often hyphenated (e.g., 'special-attack')
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	// Print Types
	fmt.Println("Types:")
	for _, pokemonType := range pokemon.Types {
		// Example output format: - normal
		fmt.Printf("  - %s\n", pokemonType.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *Config, args []string) error {
	if len(cfg.Pokedex) == 0 {
		fmt.Println("You have not caught any Pokemon yet.")
		return nil
	}

	fmt.Println("Caught Pokemon:")
	for name := range cfg.Pokedex {
		fmt.Printf("- %s\n", name)
	}

	return nil
}
