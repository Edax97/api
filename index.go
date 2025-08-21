package main

import (
	"poke/api/pokeEntity"
	"poke/api/pokeServer"
	"poke/api/pokeapiProvide"
)

func main() {
	server := pokeServer.NewPokeServer()
	api := pokeapiProvide.NewPokeAPI()
	poke := pokeEntity.NewPokemonAdapter()

	server.RegisterRoutes(api, poke)
	server.Start()
}
