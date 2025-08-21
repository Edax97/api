package pokeServer

import "github.com/rs/cors"

const FRONT_ORIGIN = "https://poke-app-ashen.vercel.app/"

type CorsConfig struct {
	*cors.Cors
}

func NewCorsConfig() *CorsConfig {
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", FRONT_ORIGIN, "*"},
		AllowCredentials: true,
		// Enable Debugging for testing, consider disabling in production
		Debug: true,
	})
	return &CorsConfig{c}
}
