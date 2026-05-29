package utils

import (
	"encoding/json"
	"livestream/models"
	"net/http"
)

func SendError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(models.AuthResponse{Error: message})
}

func SendSuccess(w http.ResponseWriter, statusCode int, response models.AuthResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
