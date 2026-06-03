//Пакет server нужен для того, что бы сформировать и вернуть http сервер с уже настроенными параметрами и хэндлерами.
package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
) 

func CreateServer(l *log.Logger) *http.Server {

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.MainHandle)
	mux.HandleFunc("/upload", handlers.Upload)

	var server http.Server = http.Server{
		Addr: 			":8080",
		Handler:		mux,
		ErrorLog:		l,
		ReadTimeout: 	time.Duration(5) * time.Second,
		WriteTimeout: 	time.Duration(10) * time.Second,
		IdleTimeout: 	time.Duration(15) * time.Second,
	}

	return &server	
}