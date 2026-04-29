package service

import (
	"go-url-shortener/config"
	"go-url-shortener/utils"
)

func CreateShortURL(originalURL string) (string, error) {
	code := utils.GenerateCode()

	_, err := config.DB.Exec(
		"INSERT INTO urls(code, original_url) VALUES($1, $2)",
		code, originalURL,
	)
	if err != nil {
		return "", err
	}

	return "http://localhost:8080/" + code, nil
}

func GetOriginalURL(code string) (string, error) {
	val, err := config.RDB.Get(config.Ctx, code).Result()
	if err == nil {
		return val, nil
	}

	var originalURL string
	err = config.DB.QueryRow(
		"SELECT original_url FROM urls WHERE code=$1",
		code,
	).Scan(&originalURL)

	if err != nil {
		return "", err
	}

	config.RDB.Set(config.Ctx, code, originalURL, 0)

	return originalURL, nil
}
