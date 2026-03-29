package utils

import (
	"encoding/json"
	"net/http"
)

// ApiSuccess writes a JSON response with the given data and status code.
func ApiSuccess(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

// ApiError writes a JSON response with the given status code and error message.
func ApiError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// DecodeJSON decodes the JSON from the request body into the given data.
func DecodeJSON(r *http.Request, data any) error {
	return json.NewDecoder(r.Body).Decode(data)
}
