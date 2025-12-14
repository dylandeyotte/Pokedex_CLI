package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func repl(config *config) {
	scanner := bufio.NewScanner(os.Stdin)

	// Parse command
	for {
		fmt.Print("Pokedex >")
		scanner.Scan()
		text := scanner.Text()
		cleanText := cleanInput(text)
		first := cleanText[0]
		var str string

		if len(cleanText) > 1 {
			str = cleanText[1]
		} else {
			str = ""
		}

		commandMap := getCommands()

		// Activate command
		_, ok := commandMap[first]
		if !ok {
			fmt.Printf("Command not found")
		} else {
			err := commandMap[first].callback(str, config)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	words := strings.Fields(lower)
	return words
}

func getCommands() map[string]cliCommand {
	var cliMap = map[string]cliCommand{
		"map": {
			name:        "map",
			description: "Lists map locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Returns to previous map page",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Lists pokemon in the area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "View pokemon info",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "View pokemon caught",
			callback:    commandPokedex,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
	return cliMap
}

func commandHelp(input string, config *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, v := range getCommands() {
		fmt.Println(v.name+":", v.description)
	}
	return nil
}

func commandExit(input string, config *config) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
