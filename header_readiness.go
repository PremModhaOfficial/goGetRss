package main

import (
	"net/http"
)

func handlerReadyness(w http.ResponseWriter, r *http.Request) {
	responceWithJSON(w, http.StatusOK, struct{}{})
}
