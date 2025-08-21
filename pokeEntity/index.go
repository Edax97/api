package pokeEntity

import (
	"github.com/mtslzr/pokeapi-go/structs"
)

type PokemonAdapter struct{}

func (a *PokemonAdapter) ParsePokemon(pok *structs.Pokemon) *PokemonEntity {
	return newPokemonEntity(pok)
}
func NewPokemonAdapter() *PokemonAdapter {
	return &PokemonAdapter{}
}
