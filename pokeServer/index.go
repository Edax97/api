package pokeServer

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

const PORT = 8000
const HOST = "127.0.0.1"

type PokeServer struct {
	*http.ServeMux
	port         int
	host         string
	apiProvider  APIPort
	pokeProvider PokeEntityPort
}

func NewPokeServer() *PokeServer {
	return &PokeServer{
		ServeMux: http.NewServeMux(),
		port:     PORT,
		host:     HOST,
	}
}

func (p *PokeServer) RegisterRoutes(api APIPort, poke PokeEntityPort) {
	p.apiProvider = api
	p.pokeProvider = poke
	p.ServeMux.HandleFunc("GET /poke/{name}", p.getPokeHandler)
	p.ServeMux.HandleFunc("GET /pokelist/", p.pokeListHandler)
	p.ServeMux.HandleFunc("GET /", p.rootHandler)
}

func (p *PokeServer) Start() {
	c := NewCorsConfig()
	log.Println("Server: Starting on port " + strconv.Itoa(p.port))
	http.ListenAndServe(":"+strconv.Itoa(p.port), c.Handler(p.ServeMux))
}

func (p *PokeServer) pokeListHandler(w http.ResponseWriter, _ *http.Request) {
	l, err := p.apiProvider.GetPokemonList()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
	w.WriteHeader(http.StatusOK)
	res, err := json.Marshal(l)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error marshalling response"))
		return
	}
	w.Write(res)
}

func (p *PokeServer) getPokeHandler(w http.ResponseWriter, r *http.Request) {
	param := r.PathValue("name")
	if param == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	pkmAPI, err := p.apiProvider.GetPokemon(param)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error getting pokemon"))
		return
	}
	pokemon := p.pokeProvider.ParsePokemon(pkmAPI)
	res, err := json.Marshal(pokemon)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error marshalling response"))
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func (p *PokeServer) rootHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Poke API Server"))
}
