package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"github.com/ziad-ziad/pokedex/internal/pokecache"
)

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

type Pokemon struct {
	Name string		   `json:"name"`
	BaseExperience int `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort int `json:"effort"`
		Stat struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
}

// handles cache lookup, network fetch, caching, and pagination update for a given URL
func FetchLocationArea(cfg *pokecache.Cache, url string) (*locationAreaResponse, error) {
	var result locationAreaResponse

	// cache hit: unmarshal and return without making an api request
	if val, ok := cfg.Get(url); ok {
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

	// read the full response body so we can cache the raw bytes
	data, err := io.ReadAll(resp.Body)
	if err != nil {
			return nil, err
	}

	cfg.Add(url, data)

	if err := json.Unmarshal(data, &result); err != nil {
			return nil, err
	}

	return &result, nil
}

// fetches and caches explore data for a given location area URL.
func FetchExploreArea(cfg *pokecache.Cache, url string) (*exploreResponse, error) {
    var result exploreResponse

	// cache hit: unmarshal and return without making an api request
	if val, ok := cfg.Get(url); ok {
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

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("location area not found")
	}

	// read the full response body so we can cache the raw bytes
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	cfg.Add(url, data)

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// fetches and caches pokemon data by name
func FetchPokemon(cache *pokecache.Cache, name string) (*Pokemon, error) {
	var result Pokemon

	url := "https://pokeapi.co/api/v2/pokemon/" + name

	// cache hit: unmarshal and return without making an api request
	if val, ok := cache.Get(url); ok {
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

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("pokemon %v not found", name)
	}
	
	// read the full response body so we can cache the raw bytes
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	cache.Add(url, data)

	if err = json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil

}