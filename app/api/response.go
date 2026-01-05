package api

import (
	"encoding/json"
	"net/http"
)

func OKResponse(w http.ResponseWriter, data any) {
	w.Header().Add("Content-Type", "application/json")

	bytData, err := json.Marshal(data)
	if err != nil {
		return
	}

	_, err = w.Write(bytData)
	if err != nil {
		return
	}
}

func ErrorResponse(w http.ResponseWriter, status int, message string) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(status)

	bytData, err := json.Marshal(map[string]string{"error": message})
	if err != nil {
		return
	}

	_, err = w.Write(bytData)
	if err != nil {
		return
	}
}
