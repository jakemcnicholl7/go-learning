package main

import "computer/internal/api"
import "net/http"
import "log"

func main() {
	http.HandleFunc("/calculate", api.CalculateHandler)
	url := "127.0.0.1:8080"
	log.Printf("Launching server on '%s'", url)
	http.ListenAndServe(url, nil)
}