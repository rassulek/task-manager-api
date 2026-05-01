package services

import "github.com/go-resty/resty/v2"

func GetQuote() string {
	client := resty.New()

	resp, _ := client.R().
		Get("https://api.quotable.io/random")

	return string(resp.Body())
}
