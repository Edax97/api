package pokeapiProvide

import (
	"github.com/mtslzr/pokeapi-go"
	"github.com/mtslzr/pokeapi-go/structs"
	"log"
)

const LISTSIZE = 10000

type PokeAPI struct {
}

func NewPokeAPI() *PokeAPI {
	return &PokeAPI{}
}

func (p *PokeAPI) GetPokemonList() ([]structs.Result, error) {
	r, err := pokeapi.Resource("pokemon", 0, LISTSIZE)
	if err != nil {
		return nil, err
	}
	log.Println("pokemon-API: GET pokemon resources")
	return r.Results, err
}

func (p *PokeAPI) GetPokemon(id string) (*structs.Pokemon, error) {
	r, err := pokeapi.Pokemon(id)
	if err != nil {
		return nil, err
	}
	log.Println("pokemon-API: GET pokemon " + id)
	return &r, err
}
