package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/PremModhaOfficial/practice/rssagg/internal/auth"
	"github.com/PremModhaOfficial/practice/rssagg/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerGetUsers(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetApiKey(r.Header)
	if err == nil {
		responceWithErr(w, http.StatusForbidden, fmt.Sprintf("Auth Erro: %s", err))
	}

	user, err := apiCfg.DB.GetUserByApiKey(r.Context(), apiKey)
	if err != nil {
		responceWithErr(w, http.StatusNotFound, fmt.Sprintf("User not found: %s", err))
	}

	responceWithJSON(w, http.StatusOK, databaseUserToUser(user))
}

func (apiCfg *apiConfig) handlerCreateUsers(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name string `json:"name"`
	}
	log.Println(apiCfg)

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		responceWithErr(w, http.StatusBadRequest, fmt.Sprintf("error parsing json: %v", err))
		return
	}

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      params.Name,
	})
	if err != nil {
		responceWithErr(w, http.StatusBadRequest, fmt.Sprintf("Error Creating User: %s", err))
		return
	}
	responceWithJSON(w, http.StatusOK, databaseUserToUser(user))
}
