package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type EfimServ struct {
	Logger *log.Logger
	Servak *http.Server
}

func MakeServer(L *log.Logger) (srv *EfimServ) {

	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.Handle1)
	mux.HandleFunc("/upload", handlers.Handle2)

	srv = &EfimServ{
		Servak: &http.Server{
			Addr:         ":8080",
			Handler:      mux,
			ErrorLog:     L,
			ReadTimeout:  time.Duration(5 * time.Second),
			WriteTimeout: time.Duration(10 * time.Second),
			IdleTimeout:  time.Duration(15 * time.Second),
		},
	}

	return srv
}
