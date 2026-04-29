package main

import (
	"log"
	"net/http"

	"go-url-shortener/config"
	"go-url-shortener/handler"
)

func main() {
	config.InitDB()
	config.InitRedis()

	http.HandleFunc("/shorten", handler.ShortenHandler)
	http.HandleFunc("/", handler.RedirectHandler)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
