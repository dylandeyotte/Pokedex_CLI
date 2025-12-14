package main

import (
	"time"

	"github.com/dylandeyotte/pokedexcli/internal/pokecache"
)

func main() {

	cfg := config{
		Next:     nil,
		Previous: nil,
		Cache:    pokecache.NewCache(20 * time.Second),
		Pokedex:  make(map[string]pokemonEntry),
		List:     make(map[int]string),
	}
	repl(&cfg)
}
