package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
    "errors"
	"github.com/ziad-ziad/pokedex/internal/pokecache"
)

// defines a single REPL command with its metadata and execution logic
type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

// config holds pagination state and the shared cache 
type config struct {
	Next      *string
	Previous  *string
	pokeCache pokecache.Cache
}

// locationAreaResponse has the JSON structure returned by the location-area endpoint
type locationAreaResponse struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

type exploreResponse struct {
    PokemonEncounters []struct {
        Pokemon struct {
            Name string `json:"name"`
        } `json:"pokemon"`
    } `json:"pokemon_encounters"`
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
	return fetchLocationArea(cfg, url)
}

// fetches the previous 20 location areas and updates pagination
// if already on the first page, prints a message and returns early
func mapbCommand(cfg *config, args []string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	return fetchLocationArea(cfg, *cfg.Previous)
}

// handles cache lookup, network fetch, caching, and pagination update for a given URL
func fetchLocationArea(cfg *config, url string) error {
	// cache hit: unmarshal and return without making an api request
	if val, ok := cfg.pokeCache.Get(url); ok {
		var result locationAreaResponse
		if err := json.Unmarshal(val, &result); err != nil {
			return err
		}
		cfg.Next = result.Next
		cfg.Previous = result.Previous
		for _, area := range result.Results {
			fmt.Println(area.Name)
		}
		return nil
	}

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// read the full response body so we can cache the raw bytes
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	cfg.pokeCache.Add(url, data)

	var result locationAreaResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return err
	}

	cfg.Next = result.Next
	cfg.Previous = result.Previous
	for _, area := range result.Results {
		fmt.Println(area.Name)
	}
	return nil
}

// fetches and caches explore data for a given location area URL.
func fetchExploreArea(cfg *config, url string) (*exploreResponse, error) {
    var result exploreResponse

	// cache hit: unmarshal and return without making an api request
	if val, ok := cfg.pokeCache.Get(url); ok {
		if err := json.Unmarshal(val, &result); err != nil {
			return nil, err
		}
		return &result, nil
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 400 {
		return nil, fmt.Errorf("location area not found")
	}

	// read the full response body so we can cache the raw bytes
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	cfg.pokeCache.Add(url, data)

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// explores a location area and prints all pokemon encounters found there.
func exploreCommand(cfg *config, args []string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location area name")
	}

	area := args[0]
	fmt.Printf("Exploring %s...\n", area)

	url := "https://pokeapi.co/api/v2/location-area/" + area
	result, err := fetchExploreArea(cfg, url)
	if err != nil {
		return err
	}

	fmt.Println("Found pokemon:")
	for _, encounter := range result.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func main() {
	// cfg tracks pagination state and the shared cache
	cfg := &config{
		pokeCache: *pokecache.NewCache(5 * time.Second),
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