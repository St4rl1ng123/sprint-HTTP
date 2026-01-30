package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	//create logger
	logger := log.New(os.Stdout, "app: ", log.LstdFlags)

	//create server
	srv := server.NewServer(logger)

	//LETS GO
	err := srv.HTTPServer.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}

//maybe workin
