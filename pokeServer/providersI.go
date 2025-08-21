package pokeServer

import (
	"github.com/mtslzr/pokeapi-go/structs"
	"poke/api/pokeEntity"
)

type APIPort interface {
	GetPokemonList() ([]structs.Result, error)
	GetPokemon(id string) (*structs.Pokemon, error)
}

type PokeEntityPort interface {
	ParsePokemon(pokeAPI *structs.Pokemon) *pokeEntity.PokemonEntity
}
