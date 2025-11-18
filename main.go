package main

import (
	"github.com/atul-engineer/go-microservices-training/internal/servers"
	"github.com/atul-engineer/go-microservices-training/internal/users"
)

func main() {
	server := servers.NewServer()

	users := users.NewUserHandler(server)
	users.RegisterRoutes()

	if err := server.Start(); err != nil {
		panic(err)
	}
}