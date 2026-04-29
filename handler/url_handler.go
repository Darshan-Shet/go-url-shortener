package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"go-url-shortener/service"
)

type Request struct {
	URL string `json:"url"`
}

func ShortenHandler(w http.ResponseWriter, r *http.Request) {
	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.URL == "" {
		http.Error(w, "Invalid request", 400)
		return
	}

	result, err := service.CreateShortURL(req.URL)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"short_url": result,
	})
}

func RedirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:]

	url, err := service.GetOriginalURL(code)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}
