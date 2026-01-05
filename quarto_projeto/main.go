package main

import (
	"QUARTO_PROJETO/handlers"
	"net/http"
)

func main() {
	http.HandleFunc("/ping", handlers.Ping)
	http.ListenAndServe(":8080", nil)
}
