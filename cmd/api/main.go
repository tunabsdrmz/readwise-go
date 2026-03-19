package main

import (
	"fmt"
	"log"
	"readwise-go/internal/config"
	"readwise-go/internal/db"
	"readwise-go/internal/server"
)

func main() {
	storage := db.NewPostgresStorage(config.Envs.DatabaseURL)

	db, err := storage.Init()
	if err != nil {
		log.Fatal(err)
	}

	apiServer := server.NewAPIServer(fmt.Sprintf(":%s", config.Envs.Port), db)
	apiServer.Run()
}