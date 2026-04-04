package main

import (
	"log"
	"net/http"
	"os"
	"final-project/pkg/db"
	_ "modernc.org/sqlite"
	"final-project/pkg/api"
)

func main() {
	err := db.Init("scheduler.db")
    if err != nil {
        log.Fatal(err)
    }

	api.Init()

	webDir := "./web"

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Println("Server started on port:", port)

	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}