package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

func commandExplore(location string, config *config) error {
	url := "https://pokeapi.co/api/v2/location-area/" + location
	var exploreData exploreResponse

	// Use the cache if applicable
	entry, ok := config.Cache.Get(url)
	if ok {
		if err := json.Unmarshal(entry, &exploreData); err != nil {
			return err
		}
		fmt.Println("Exploring", location+"...")
		pokemonList := []string{}
		for _, encounter := range exploreData.PokemonEncounters {
			pokemonList = append(pokemonList, encounter.Pokemon.Name)
		}
		num := rand.Intn(len(pokemonList))
		fmt.Println("A wild", pokemonList[num], "appeared!")
		return nil

		// Make HTTP request
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		// Cache data
		config.Cache.Add(url, data)

		// Unmarshal data
		if err := json.Unmarshal(data, &exploreData); err != nil {
			return err
		}
		// Print data
		fmt.Println("Exploring", location+"...")
		pokemonList := []string{}
		for _, encounter := range exploreData.PokemonEncounters {
			pokemonList = append(pokemonList, encounter.Pokemon.Name)
		}
		num := rand.Intn(len(pokemonList))
		fmt.Println("A wild", pokemonList[num], "appeared!")
		return nil
	}
}

func commandMap(input string, config *config) error {
	var locations locationRepsonse
	var url string

	// Find the URL
	if config.Next == nil {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = *config.Next
	}

	// Use the cache if applicable
	entry, ok := config.Cache.Get(url)
	if ok {
		if err := json.Unmarshal(entry, &locations); err != nil {
			return err
		}

		for _, location := range locations.Results {
			fmt.Println(location.Name)
		}

		config.Next = locations.Next
		config.Previous = locations.Previous

		return nil

		// Make HTTP request
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		// Cache data
		config.Cache.Add(url, data)

		// Unmarshal data
		if err := json.Unmarshal(data, &locations); err != nil {
			return err
		}

		// Print data
		for _, location := range locations.Results {
			fmt.Println(location.Name)
		}

		config.Next = locations.Next
		config.Previous = locations.Previous

		return nil
	}
}

func commandMapb(input string, config *config) error {
	var locations locationRepsonse
	var url string

	if config.Previous != nil {
		url = *config.Previous

		// Use the cache if applicable
		entry, ok := config.Cache.Get(url)
		if ok {
			if err := json.Unmarshal(entry, &locations); err != nil {
				return err
			}
			for _, location := range locations.Results {
				fmt.Println(location.Name)
			}
			config.Next = locations.Next
			config.Previous = locations.Previous

			// Make HTTP request
		} else {
			resp, err := http.Get(url)
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			data, err := io.ReadAll(resp.Body)
			if err != nil {
				return err
			}
			// Cache data
			config.Cache.Add(url, data)

			// Unmarshal data
			if err := json.Unmarshal(data, &locations); err != nil {
				return err
			}

			// Print data
			for _, location := range locations.Results {
				fmt.Println(location.Name)
			}
			config.Next = locations.Next
			config.Previous = locations.Previous
		}
	} else {
		fmt.Println("You are on the first page")
	}
	return nil
}
