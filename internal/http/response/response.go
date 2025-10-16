package response

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Type    string `json:"type"`
	Message any    `json:"message"`
}

func SendJson(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)
}

func SendError(error string) Response {
	return Response{
		Type:    "Error",
		Message: error,
	}
}
