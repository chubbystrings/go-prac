package main

import (
	"log"
	"net/http"
	"time"
)

type application struct {
	errorLog *log.Logger
	infoLog  *log.Logger
	UserRepo UserRepository
	templateDir string
}

func (app *application) serve(addr string) error {
	
	server := http.Server{
		Addr: addr,
		ReadTimeout: 2 * time.Second,
		Handler: app.routes(),
	}

	return server.ListenAndServe()

}
