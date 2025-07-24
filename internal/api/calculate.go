package api

import "encoding/json"
import "net/http"
import "fmt"

import "computer/internal/calculating"


type CalculateRequest struct {
	Expression string `json:"expression"`
}

type CalculateResponse struct {
	Solution float64 `json:"solution"`
}


func CalculateHandler(w http.ResponseWriter, r *http.Request) {
	if !validateIsPost(w, r) {
		return
	}

	var request CalculateRequest
	successfullyDecoded := decode(request, r, w)
	if !successfullyDecoded {
		return
	}

	c := calculating.Calculator{Expression: request.Expression}
	solution := c.Calculate()

	var response CalculateResponse = CalculateResponse{Solution: solution}
	encode(response, w)
	return
}

func encode[T any](response T, w http.ResponseWriter) bool {
	w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
	return true
}

func decode[T any](request T, r *http.Request, w http.ResponseWriter) bool {
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        fmt.Fprintf(w, "Invalid JSON data: %v", err)
        return false
    }
	return true
}

func validateIsPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "POST method must be used", http.StatusMethodNotAllowed)
		return false
	}
	return true
}
