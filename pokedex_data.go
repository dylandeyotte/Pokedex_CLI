package main

type pokemonEntry struct {
	Name   string
	Number int
	Height float64
	Weight float64
	Types  []string
	Stats  struct {
		hp             int
		attack         int
		defence        int
		specialAttack  int
		specialDefence int
		speed          int
	}
}
