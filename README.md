# Pokedex CLI

A small interactive Pokedex for the terminal, written in Go. It's a REPL that talks to the public [PokeAPI](https://pokeapi.co/): you can browse location areas, see which Pokemon live there, try to catch them, and look at what you've caught. API responses are kept in an in-memory cache, so repeat lookups don't hit the network.

> I built this as a learning project while taking the [Build a Pokedex in Go](https://www.boot.dev/courses/build-pokedex-cli-golang) course on [Boot.dev](https://www.boot.dev).
>
> 🎓 **Course completed:** [view certificate](https://www.boot.dev/certificates/a1edb77f-814a-4bac-bf8f-180137c29c4b)

## Features

- **Interactive REPL** with a `Pokedex >` prompt. Input is case-insensitive and extra whitespace is ignored.
- **Paged location browsing** with `map` (next 20) and `mapb` (previous 20).
- **Area exploration** that lists the Pokemon you can meet in a location area.
- **Catching**: the higher a Pokemon's base experience, the harder it is to catch.
- **A personal Pokedex**: inspect the height, weight, base stats and types of Pokemon you've caught.
- **Response caching**: a thread-safe cache with time-based expiry (5 minutes by default) speeds up repeat requests.

## Getting started

### Requirements

- Go (the version listed in [`go.mod`](go.mod))
- An internet connection, because data comes from [pokeapi.co](https://pokeapi.co/)

### Run it

```bash
git clone https://github.com/yevvhen/pokedexcli.git
cd pokedexcli
go run .
```

Or build a binary:

```bash
go build -o pokedexcli
./pokedexcli
```

## Commands

| Command             | Description                                                     |
| ------------------- | --------------------------------------------------------------- |
| `help`              | Show the welcome message and list every command                 |
| `map`               | Show the next 20 location areas                                 |
| `mapb`              | Show the previous 20 location areas                             |
| `explore <area>`    | List the Pokemon found in a location area                       |
| `catch <pokemon>`   | Throw a Pokeball at a Pokemon and try to catch it               |
| `inspect <pokemon>` | Show the details of a Pokemon you have caught                   |
| `pokedex`           | List every Pokemon you have caught                              |
| `exit`              | Close the Pokedex                                               |

## Example session

```text
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
sunyshore-city-area
...
Pokedex > explore pastoria-city-area
tentacool
tentacruel
magikarp
gyarados
...
Pokedex > catch pikachu
Throwing a Pokeball at pikachu...
pikachu was caught!
You may now inspect it with the inspect command.
Pokedex > inspect pikachu
Height: 4
Weight: 60
Stats:
  -hp: 35
  -attack: 55
  -defense: 40
  -special-attack: 50
  -special-defense: 50
  -speed: 90
Types:
  - electric
Pokedex > pokedex
Your Pokedex:
 - pikachu
Pokedex > exit
Closing the Pokedex... Goodbye!
```

## Project structure

```text
pokedexcli/
├── main.go                 # Entry point: command registry and app config
├── repl.go                 # REPL loop and input parsing
├── repl_test.go
├── command_*.go            # One file per CLI command
└── internal/
    ├── pokeapi/            # PokeAPI HTTP client and response types
    │   ├── client.go
    │   ├── location_areas.go
    │   ├── location_area.go
    │   └── pokemon.go
    └── pokecache/          # Thread-safe in-memory cache with expiry
        ├── cache.go
        └── cache_test.go
```

## How it works

- **Commands** are kept in a registry (`map[string]cliCommand`). Each one has a callback with the signature `func(*config, ...string) error`, so adding a command means writing one function and adding one registry entry.
- **Shared state**, such as pagination URLs, the API client and your caught Pokemon, lives in a single `config` struct that every command receives.
- **The cache** (`internal/pokecache`) stores raw response bytes by URL and guards them with a `sync.RWMutex`. A background goroutine driven by a `time.Ticker` removes entries older than the configured interval.
- **Catch chance** is `(635 - baseExperience) / 635`, so a Pokemon like Pikachu is easy to catch and a legendary is much harder.

## Testing

```bash
go test ./...
```

The tests cover input cleaning in the REPL and the cache's add, get and expiry behaviour.

## What I learned

- Building an interactive REPL in Go with `bufio.Scanner`
- Calling a REST API with `net/http` and decoding JSON into structs
- Writing a concurrency-safe cache with mutexes, goroutines and tickers
- Splitting a Go project into packages under `internal/`
- Writing table-driven unit tests

## Acknowledgements

- [Boot.dev](https://www.boot.dev) for the course and project guidelines
- [PokeAPI](https://pokeapi.co/) for the free Pokemon data
