package main

import (
	"efurniturebe/internal/app"
	"efurniturebe/internal/config"
	"efurniturebe/internal/db"
	"log"
	"net/http"
)

func main() {

	cfg := config.LoadConfig()

	// init db
	database := db.NewDB(cfg)
	defer database.Close()

	r := app.NewApp()

	log.Println("Server running on : 8080")

	if err := http.ListenAndServe(cfg.Port, r); err != nil {
		log.Fatal(err)
	}

}
