package handlers

import (
	"net/http"

	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/response"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	response.Success(w, map[string]string{"message": "Welcome to the Go Gorilla backend!"})
}

func UsersHandler(w http.ResponseWriter, r *http.Request) {
	response.Success(w, map[string]string{"message": "Users endpoint"})
}
