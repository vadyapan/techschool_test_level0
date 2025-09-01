package render

import (
	"encoding/json"
	"net/http"
)

func JSON(w http.ResponseWriter, body any, statusCode int) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(statusCode)

	err := json.NewEncoder(w).Encode(body)
	if err != nil {
		http.Error(w, "json encode error", http.StatusBadRequest)
		panic(err)
	}
}
