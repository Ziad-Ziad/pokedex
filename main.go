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

	"github.com/ziad-ziad/pokedex/internal/pokecache"
)

// defines a single REPL command with its metadata and execution logic
type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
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
	}
}

// end the program
func exitCommand(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

// prints all available commands and their descriptions.
func helpCommand(cfg *config) error {
	println("Welcome to the Pokedex!")
	println("Usage:\n")
	for k, v := range commands() {
		fmt.Printf("%v: %v\n", k, v.description)
	}
	return nil
}

// fetches the next 20 location areas and updates pagination state
// serves from cache if available, otherwise fetches from the network and caches the response
func mapCommand(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.Next != nil {
		url = *cfg.Next
	}

	// cache hit: unmarshal and return without making an api request
	if val, ok := cfg.pokeCache.Get(url); ok {
		var result locationAreaResponse
		err := json.Unmarshal(val, &result)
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

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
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
	err = json.Unmarshal(data, &result)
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
func mapbCommand(cfg *config) error {
	var result locationAreaResponse

	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfg.Previous

	// cache hit: unmarshal and return without making an api request
	if val, ok := cfg.pokeCache.Get(url); ok {
		err := json.Unmarshal(val, &result)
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

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	cfg.pokeCache.Add(url, data)

	err = json.Unmarshal(data, &result)
	if err != nil {
		return err
	}

	for _, v := range result.Results {
		fmt.Println(v.Name)
	}
	cfg.Next = result.Next
	cfg.Previous = result.Previous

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
		firtWord := cleanInput(scanner.Text())[0]

		command, exists := commands()[firtWord]
		if exists {
			err := command.callback(cfg)
			if err != nil {
				fmt.Printf("Error executing command: %v", err)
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