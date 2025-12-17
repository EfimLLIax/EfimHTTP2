package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	var ServLog = log.New(os.Stdout, "Start server: ", log.LstdFlags)

	StartServ := server.MakeServer(ServLog)

	err := StartServ.Servak.ListenAndServe()

	if err != nil {
		log.Fatal("Error when starting the server:", err)
	}

}
