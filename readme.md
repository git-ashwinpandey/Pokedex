# Pokedex CLI

A command-line Pokedex REPL (Read–Eval–Print Loop) built in Go. This application allows users to explore the Pokémon world via the PokeAPI, catch Pokémon, inspect their stats, and maintain a personal Pokedex.

## Features

- Interactive REPL: A command-line interface that accepts text commands.
- PokeAPI integration: Fetches real data about locations and Pokémon.
- Caching system: Custom in-memory cache (`pokecache`) to minimize API calls.
- Game mechanics:
  - Explore map locations.
  - Catch Pokémon with a chance-based mechanic derived from base experience.
  - Inspect caught Pokémon stats (height, weight, stats, types).

## Installation

Ensure you have Go installed (version 1.20+ recommended).

Clone the repository:

```bash
git clone https://github.com/ap-ashwinpandey/Pokedex.git
cd Pokedex
```

Run the application:

```bash
go run .
```

Run tests:

```bash
go test ./...
```

## Usage

Once the REPL is running, use the following commands.

### Map navigation

- `map` — Display the next 20 location areas.
- `mapb` — Display the previous 20 location areas.
- `explore <area_name>` — List all Pokémon found in a specific area.  
  Example:
  ```bash
  explore pastoria-city-area
  ```

### Pokémon interaction

- `catch <pokemon_name>` — Attempt to catch a Pokémon. Success depends on the Pokémon's base experience.  
  Example:
  ```bash
  catch pikachu
  ```
- `inspect <pokemon_name>` — View details (stats, types, etc.) of a caught Pokémon. You cannot inspect Pokémon you haven't caught.  
  Example:
  ```bash
  inspect pikachu
  ```
- `pokedex` — List all the Pokémon you have successfully caught.

### System

- `help` — Print the help menu.
- `exit` — Close the Pokedex.

## Project Structure

- `main.go` — Entry point: initializes configuration and starts the REPL loop.
- `repl/` — Command logic (`commands.go`), input sanitization (`repl.go`), and state management.
- `pokeapi/` — Client logic for interacting with the PokeAPI (JSON structs and HTTP requests).
- `pokecache/` — Thread-safe caching package with periodic reaping of old entries.