# Pokedex CLI

A command-line Pokedex built in Go to the Pokemon world, catch Pokemon, and build your Pokedex all from the terminal.

Uses the [PokéAPI](https://pokeapi.co/) for live data with caching to minimize network requests.

## Requirements

- Go 1.21+

## Installation

```bash
git clone https://github.com/ziad-ziad/pokedex.git
cd pokedex
go run .
```

## Usage

```bash
Pokedex > <command> [argument]
```

### Commands

| Command | Argument | Description |
|---|---|---|
| `help` | — | List all available commands |
| `map` | — | Display the next 20 location areas |
| `mapb` | — | Display the previous 20 location areas |
| `explore` | `<area>` | List all Pokemon in a location area |
| `catch` | `<pokemon>` | Attempt to catch a Pokemon |
| `pokedex` | — | List all caught Pokemon |
| `exit` | — | Exit the Pokedex |

### Example

```bash
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore pastoria-city-area
Found pokemon:
 - shellos
 - gyarados
 - golduck
 ...

Pokedex > catch gyarados
Throwing a Pokeball at gyarados...
gyarados was caught!

Pokedex > pokedex
Your Pokedex:
 - gyarados
```

## Project Structure

```
.
├── main.go                         # REPL loop and command handlers
└── internal/
    ├── pokeapi/
    │   └── pokeapi.go              # PokéAPI client and response types
    └── pokecache/
        ├── pokecache.go            # Thread-safe in-memory cache with TTL
        └── pokecache_test.go       # Cache unit tests
```
