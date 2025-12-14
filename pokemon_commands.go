package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sort"
)

func commandPokedex(input string, config *config) error {
	// Extract numbers
	keys := []int{}
	for k := range config.List {
		keys = append(keys, k)
	}
	// Sort numbers
	sort.Ints(keys)

	// Print pokemon numerically
	fmt.Println("Your pokemon:")
	for _, num := range keys {
		fmt.Println(config.List[num])
	}
	return nil
}

func commandInspect(pokemon string, config *config) error {
	pkm := config.Pokedex[pokemon]

	// Check if pokemon is caught
	_, ok := config.Pokedex[pokemon]
	if !ok {
		fmt.Println(pokemon, "not in pokedex!")
		return nil
	}

	// Print data
	fmt.Println("Name:", pkm.Name)
	fmt.Println("Number:", pkm.Number)
	fmt.Println("Height:", pkm.Height, "m")
	fmt.Println("Weight:", pkm.Weight, "kg")
	fmt.Println("Type(s)")
	fmt.Println("- ", pkm.Types[0])
	if len(pkm.Types) > 1 {
		fmt.Println("- ", pkm.Types[1])
	}
	fmt.Println("Stats")
	fmt.Println("-hp", pkm.Stats.hp)
	fmt.Println("-attack", pkm.Stats.attack)
	fmt.Println("-defence", pkm.Stats.defence)
	fmt.Println("-special-attack", pkm.Stats.specialAttack)
	fmt.Println("-special-defence", pkm.Stats.specialDefence)
	fmt.Println("-speed", pkm.Stats.speed)

	return nil
}

func addToPokedex(pokemon string, config *config) error {
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon
	var pokemonStats pokemonStats

	// Make HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	// Unmarshal data
	if err := json.Unmarshal(data, &pokemonStats); err != nil {
		return err
	}

	// Add pokemon info
	p := pokemonEntry{
		Name:   pokemonStats.Name,
		Number: pokemonStats.ID,
		Height: float64(pokemonStats.Height) / 10,
		Weight: float64(pokemonStats.Weight) / 10,
	}

	// Add pokemon types
	if len(pokemonStats.Types) == 1 {
		p.Types = append(p.Types, pokemonStats.Types[0].Type.Name)
	} else {
		p.Types = append(p.Types, pokemonStats.Types[0].Type.Name)
		p.Types = append(p.Types, pokemonStats.Types[1].Type.Name)
	}

	// Add pokemon stats
	p.Stats.hp = pokemonStats.Stats[0].BaseStat
	p.Stats.attack = pokemonStats.Stats[1].BaseStat
	p.Stats.defence = pokemonStats.Stats[2].BaseStat
	p.Stats.specialAttack = pokemonStats.Stats[3].BaseStat
	p.Stats.specialDefence = pokemonStats.Stats[4].BaseStat
	p.Stats.speed = pokemonStats.Stats[5].BaseStat

	config.Pokedex[pokemon] = p

	return nil

}

func commandCatch(pokemon string, config *config) error {
	url := "https://pokeapi.co/api/v2/pokemon-species/" + pokemon
	var pokemonData pokemonData

	// Make HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Unmarshal data
	if err := json.Unmarshal(data, &pokemonData); err != nil {
		return err
	}

	// Caluculate catch percentage
	catchRate := pokemonData.CaptureRate
	var newCatchRate int

	switch {
	case catchRate <= 51:
		newCatchRate = 0
	case catchRate <= 102:
		newCatchRate = 20
	case catchRate <= 153:
		newCatchRate = 40
	case catchRate <= 204:
		newCatchRate = 60
	case catchRate > 204:
		newCatchRate = 80
	}

	catchPercentage := newCatchRate + rand.Intn(20)

	// Print results
	fmt.Println("Throwing a Pokeball at", pokemon+"...")
	if catchPercentage >= rand.Intn(100) {
		fmt.Println(pokemon, "was caught!")

		// Add to pokedex
		_, ok := config.Pokedex[pokemon]
		if !ok {
			addToPokedex(pokemon, config)
			config.List[pokemonData.ID] = pokemonData.Name
			fmt.Println("Adding", pokemon, "to the pokedex")
		}
		return nil

	} else {
		fmt.Println(pokemon, "broke free")
		return nil
	}
}
