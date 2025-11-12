package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func responceWithErr(w http.ResponseWriter, code int, message string) {
	if code > 409 {
		log.Println("Respinding with 5XX error:", message)
	}
	type errResponse struct {
		Error string `json:"error"`
	}

	responceWithJSON(w, code, errResponse{Error: message})
}

func responceWithJSON(w http.ResponseWriter, code int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Fatalf("Failed to Marshal: %s", err)
		w.WriteHeader(500)
	}
	w.WriteHeader(code)
	w.Header().Add("Content-Type", "application/json")
	w.Write(data)
}
