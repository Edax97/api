package pokeEntity

import (
	"github.com/mtslzr/pokeapi-go/structs"
)

type PokemonEntity struct {
	Name      string   `json:"name"`
	Abilities []string `json:"abilities"`
	Sprite    string   `json:"sprite"`
	Stats     Stats    `json:"stats"`
}
type Stats struct {
	Hp             int `json:"hp"`
	Attack         int `json:"attack"`
	Defense        int `json:"defense"`
	SpecialAttack  int `json:"special_attack"`
	SpecialDefense int `json:"special_defense"`
	Speed          int `json:"speed"`
}

func newPokemonEntity(pok *structs.Pokemon) *PokemonEntity {
	abilities := make([]string, len(pok.Abilities))
	for i, ability := range pok.Abilities {
		abilities[i] = ability.Ability.Name
	}

	return &PokemonEntity{
		Name:      pok.Name,
		Abilities: abilities,
		Sprite:    pok.Sprites.FrontDefault,
		Stats: Stats{
			pok.Stats[0].BaseStat,
			pok.Stats[1].BaseStat,
			pok.Stats[2].BaseStat,
			pok.Stats[3].BaseStat,
			pok.Stats[4].BaseStat,
			pok.Stats[5].BaseStat,
		},
	}
}
