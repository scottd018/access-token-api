package main

import (
	"log"
	"net/http"

	"github.com/rs/cors"
	"github.com/scottd018/access-token-api/api/v0"
	v0 "github.com/scottd018/access-token-api/service/v0"
)

func main() {
	service, err := v0.NewService()
	if err != nil {
		log.Fatal(err)
	}

	server, err := api.NewServer(service)
	if err != nil {
		log.Fatal(err)
	}

	handler := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PATCH", "DELETE"},
		AllowedHeaders: []string{"*"},
	}).Handler(server)

	if err := http.ListenAndServe(":8081", handler); err != nil {
		log.Fatal(err)
	}
}
