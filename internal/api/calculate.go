package api

import "encoding/json"
import "net/http"
import "fmt"
import "strings"

import "computer/internal/expression"
import "log"


type CalculateRequest struct {
	Expression string `json:"expression"`
}

type CalculateResponse struct {
	Solution float64 `json:"solution"`
}


func CalculateHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Recieved raw request '%v'", r)

	if !validateIsPost(w, r) {
		return
	}

	var request *CalculateRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		logDecodingError(err, w)
		return
	}

	log.Printf("Recieved calculate request with expression '%s'", request.Expression)

	e := expression.Expression{Text: sanitiseText(request.Expression)}
	solution := e.Solve()

	var response CalculateResponse = CalculateResponse{Solution: solution}
    json.NewEncoder(w).Encode(response)
	addResponseHeaders(w)
	return
}

func sanitiseText(text string) string {
	return strings.Replace(text, " ", "", -1)
}

func addResponseHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
	return
}

func logDecodingError(e error, w http.ResponseWriter) {
	w.WriteHeader(http.StatusBadRequest)
	fmt.Fprintf(w, "Invalid JSON data: %v", e)
	return
}

func validateIsPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "POST method must be used", http.StatusMethodNotAllowed)
		return false
	}
	return true
}
