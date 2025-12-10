package main

import (
	"fmt"
	"bufio"
	"Pokedex/repl"
	"Pokedex/pokeapi"
	"os"
)

func main () {
	commands := repl.GetCommands()

	cfg := &repl.Config{
		Pokedex: make(map[string]pokeapi.PokemonInspect),
	}
	
	scanner := bufio.NewScanner(os.Stdin)

	for { // Use an infinite loop instead of checking scanner.Scan()
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break // Exit on EOF/error
		}
		
		input := scanner.Text()
		words := repl.CleanInput(input)
		
		if len(words) == 0 {
			continue
		}
		
		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}
		
		cliCommand, ok := commands[commandName]
		
		if !ok {
			fmt.Println("Unknown command. Type 'help' for a list of commands.")
			continue
		}

		// Pass the pointer to the configuration struct
		err := cliCommand.Callback(cfg, args) 

		if err != nil {
			fmt.Printf("Error running command %s: %v\n", commandName, err)
		}
	}

	if err := scanner.Err(); err != nil {
        fmt.Fprintln(os.Stderr, "reading standard input:", err)
    }
}