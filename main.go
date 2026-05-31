package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/ziad-ziad/pokedex/internal/pokeapi"
	"github.com/ziad-ziad/pokedex/internal/pokecache"
)

// defines a single REPL command with its metadata and execution logic
type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

// config holds pagination state, the shared cache, and caught pokemon
type config struct {
	Next      *string
	Previous  *string
	pokeCache pokecache.Cache
    pokedex map[string]pokeapi.Pokemon
}

// returns all available CLI commands
func commands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    exitCommand,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    helpCommand,
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world.",
			callback:    mapCommand,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas",
			callback:    mapbCommand,
		},
        "explore": {
            name:        "explore",
            description: "Displayes a list of Pokemons in an area",
            callback:    exploreCommand,
        },
        "catch": {
            name:        "catch",
            description: "Catches a pokemon",
            callback:    catchCommand,
        },
		"pokedex": {
			name:		 "pokedex",
			description: "List all caught pokemons",
			callback: 	 pokedexCommand,
		},
	}
}

// end the program
func exitCommand(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

// prints all available commands and their descriptions.
func helpCommand(cfg *config, args []string) error {
	println("Welcome to the Pokedex!")
	println("Usage:\n")
	for k, v := range commands() {
		fmt.Printf("%v: %v\n", k, v.description)
	}
	return nil
}

// fetches the next 20 location areas and updates pagination state
// serves from cache if available, otherwise fetches from the network and caches the response
func mapCommand(cfg *config, args []string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.Next != nil {
		url = *cfg.Next
	}
    result, err := pokeapi.FetchLocationArea(&cfg.pokeCache, url)
    if err != nil {
        return err
    }
    cfg.Next = result.Next
    cfg.Previous = result.Previous
    for _, area := range result.Results {
        fmt.Println(area.Name)
    }

    return nil
}

// fetches the previous 20 location areas and updates pagination
// if already on the first page, prints a message and returns early
func mapbCommand(cfg *config, args []string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
    result, err := pokeapi.FetchLocationArea(&cfg.pokeCache, *cfg.Previous)
    if err != nil {
        return err
    }
    cfg.Next = result.Next
    cfg.Previous = result.Previous
    for _, area := range result.Results {
        fmt.Println(area.Name)
    }
    return nil
}


// explores a location area and prints all pokemon encounters found there.
func exploreCommand(cfg *config, args []string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location area name")
	}

	area := args[0]
	fmt.Printf("Exploring %s...\n", area)

	url := "https://pokeapi.co/api/v2/location-area/" + area
    result, err := pokeapi.FetchExploreArea(&cfg.pokeCache, url)
	if err != nil {
		return err
	}

	fmt.Println("Found pokemon:")
	for _, encounter := range result.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

// attempts to catch a pokemon based on its base experience.
func catchCommand(cfg *config, args []string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location area name")
	}

    name := args[0]
    fmt.Printf("Throwing a Pokeball at %v...\n", name)

    pokemon, err := pokeapi.FetchPokemon(&cfg.pokeCache, name)
    if err != nil {
        return err
    }

    // roll a random value from an exponential distribution with fixed lambda.
    // the pokemon's base experience acts as the threshold — higher base experience = harder to catch.
    const lambda = 0.01
    roll := -math.Log(1-rand.Float64()) / lambda
    if roll > float64(pokemon.BaseExperience) {
        fmt.Printf("%v was caught!\n", pokemon.Name)
        cfg.pokedex[pokemon.Name] = *pokemon

    } else {
        fmt.Printf("%v escaped!\n", pokemon.Name)
    }

    return nil
}

// prints all pokemon currently in the pokedex.
func pokedexCommand(cfg *config, args []string) error {

	if len(args) != 0 {
		return errors.New("This command does not take arugemtns")
	}

	fmt.Println("Your pokedex:")

	for k := range cfg.pokedex {
		fmt.Printf("- %v\n", k)
	}

	return nil
}

func main() {
	// cfg tracks pagination state and the shared cache
	cfg := &config{
		pokeCache: *pokecache.NewCache(5 * time.Second),
        pokedex: map[string]pokeapi.Pokemon{},
	}

	// Initializing a scanner to read input continuously from the stdin
	scanner := bufio.NewScanner(os.Stdin)

	// Start the Read-Eval-Print Loop
	for {
		fmt.Print("Pokedex > ")

		// Scan() reads the next line of input from stdin.
		scanner.Scan()

		// passing the stdin to the cleaninput function
        words := cleanInput(scanner.Text())

        if len(words) == 0 {
            continue
        }

		firtWord := words[0]

        args := []string{}
        if len(words) > 1 {
            args = words[1:]
        }

		command, exists := commands()[firtWord]
		if exists {
			err := command.callback(cfg, args)
			if err != nil {
				fmt.Printf("Error executing command: %v\n", err)
			}
		}
	}
}

// normalizing a raw input string into a slice of lowercase tokens on whitespaces and trimming extra whitespaces.
func cleanInput(text string) []string {
	words := strings.Fields(text) // Fields splits on 1 or more consecutive whitespaces
	cleaned := make([]string, len(words))
	for i, v := range words {
		cleaned[i] = strings.ToLower(v)
	}
	return cleaned
}