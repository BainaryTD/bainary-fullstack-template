package main

import (
	"log"
	"net/http"
	"os"

	"github.com/BainaryTD/bainary-fullstack-template/apps/api/internal/router"
)

func main() {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{Addr: ":" + port, Handler: router.New()}
	log.Printf("api listening on :%s", port)
	log.Fatal(server.ListenAndServe())
}
