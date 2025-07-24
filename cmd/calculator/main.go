package main

import "computer/internal/api"
import "net/http"

func main() {
	http.HandleFunc("/calculate", api.CalculateHandler)
	http.ListenAndServe("127.0.0.1:8080", nil)
}