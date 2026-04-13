package main

import (
	"log"
)

func main() {
	cfg := config{
		addr: ":8080",
		db:   dbConfig{},
	}

	api := application{
		config: cfg,
	}

	err := api.run(api.mount())
	if err != nil {
		log.Fatalf("Server has failed to start: %s", err)
	}
}
