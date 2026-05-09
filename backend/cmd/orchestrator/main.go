package main

import (
	"log"
	"os"

	"github.com/devos/orchestrator/internal/api"
)

func main() {
	port := os.Getenv("DEVOS_PORT")
	if port == "" {
		port = "7474"
	}
	srv := api.NewServer(port)
	log.Printf("DevOS orchestrator listening on :%s", port)
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
