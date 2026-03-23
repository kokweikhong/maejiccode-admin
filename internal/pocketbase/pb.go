package pocketbase

import (
	"net/http"
)

type Client struct {
    BaseURL string
    APIKey  string
    Client  *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
    return &Client{
        BaseURL: baseURL,
        APIKey:  apiKey,
        Client:  &http.Client{},
    }
}
