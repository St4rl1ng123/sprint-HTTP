package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	//create logger
	logger := log.New(os.Stdout, "SERVER: ", log.LstdFlags)

	//create server
	srv := server.NewServer(logger)

	//LETS GO
	logger.Println("Starting server on :8080...")
	if err := srv.HTTPServer.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
