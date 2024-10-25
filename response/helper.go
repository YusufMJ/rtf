package response

import (
	"encoding/json"
	"net/http"
)

func SendJSONToClient(w http.ResponseWriter, response interface{}, status int) { // Changed to accept interface{}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode data as JSON", http.StatusInternalServerError)
	}
}
