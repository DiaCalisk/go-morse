//Пакет main предназначен для создания логгера и запуска сервера.
package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)



func main() {

	logFile, err := os.OpenFile("server_log.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0755)

	if err != nil {
		log.Fatal(err)
	}

	logger := log.New(logFile, "", log.Lshortfile)
	
	server := server.CreateServer(logger)

	if err := server.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}

}	