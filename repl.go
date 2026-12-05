package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"net/http"
	"io"
	"encoding/json"
)

type replConfig struct {
	commands map[string]cliCommand
    next     *string
    previous *string
}

func StartRepl(config *replConfig) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(config)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(strings.TrimSpace(text)))
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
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
		"map": {
			name:		 "map",
			description: "gets 20 area locations",
			callback: 	 commandMap,
		},
		"mapb": {
			name: 		 "map back",
			description: "gets the previous 20 area locations",
			callback: 	 commandMapB,
		},
	}
}

func commandExit(config *replConfig) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *replConfig) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for _, cmd := range getCommands() {
		fmt.Println(cmd.name, ":", cmd.description)
	}
	return nil
}

func commandMap(config *replConfig) error {
	if config.next == nil {
		return nil
	}
	res, err := http.Get(*config.next)
	if err != nil {
		fmt.Println(err)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var locationResp LocationAreaResponse
	err = json.Unmarshal(body, &locationResp)
	if err != nil {
		return err
	}

	// update next + previous from top level returned from API
	config.next = locationResp.Next
	config.previous = locationResp.Previous

	// print results
	for _, area := range locationResp.Results {
		fmt.Println(area.Name)
	}
	return nil
}

func commandMapB(config *replConfig) error {
	if config.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	res, err := http.Get(*config.previous)
	if err != nil {
		fmt.Println(err)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var locationResp LocationAreaResponse
	err = json.Unmarshal(body, &locationResp)
	if err != nil {
		return err
	}

	// update next + previous from top level returned from API
	config.next = locationResp.Next
	config.previous = locationResp.Previous

	// print results
	for _, area := range locationResp.Results {
		fmt.Println(area.Name)
	}
	return nil
}

type cliCommand struct {
	name        string
	description string
	callback    func(*replConfig) error
}

type LocationArea struct {
    Name string `json:"name"`
    URL  string `json:"url"`
}

type LocationAreaResponse struct {
    Next     *string        `json:"next"`
    Previous *string        `json:"previous"`
    Results  []LocationArea `json:"results"`
}

