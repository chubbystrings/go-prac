package main

import (
	"log"
	"os"

	"example.com/go-wep-app/db"
)

var dbName = "web.db"
var port = ":8080"


func main() {
	dba, err := db.ConnectToDatabase(dbName)
	if err != nil {
		log.Fatal(err)
	}

	defer dba.Close()

	app := &application{
		errorLog: log.New(os.Stderr, "ERROR\t", log.Ltime|log.LstdFlags|log.Lmicroseconds|log.Lshortfile),
		infoLog:  log.New(os.Stdout, "INFO\t", log.Ltime|log.LstdFlags),
		UserRepo: NewSQLUserRepository(dba),
		templateDir: "./templates",
	}

	log.Println("listening on port: ", port)
	if err := app.serve(port); err != nil {
		log.Fatal(err)
	}

}
