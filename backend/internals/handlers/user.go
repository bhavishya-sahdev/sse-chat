package handlers

import (
	"log"
	"net/http"

	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/db"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/models"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/response"
)

func GetUserDetails(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(float64)
	var user models.User
	if err := db.DB.First(&user, uint(userID)).Error; err != nil {
		log.Printf("User lookup error: %v", err)
		http.Error(w, "User not found", http.StatusInternalServerError)
		return
	}

	response.Success(w, user)
}
