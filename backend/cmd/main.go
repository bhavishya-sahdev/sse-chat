package main

import (
	"log"
	"net/http"

	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/chat"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/db"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/handlers"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/middleware"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/models"
	"github.com/gorilla/mux"
)

func main() {
	db.InitPostgres()
	db.InitRedis()

	// Run migrations
	err := db.DB.AutoMigrate(&models.User{}, &models.Room{}, &models.Message{}, &models.RefreshToken{})
	if err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	log.Println("🚀 Backend ready (DB + Redis initialized)")

	hub := chat.NewHub()
	go hub.Run()
	chat.SubscribeRedis(hub)

	r := mux.NewRouter()
	r.Use(middleware.CORSMiddleware)

	// Public routes
	auth := r.PathPrefix("/api/auth").Subrouter()
	auth.HandleFunc("/register", handlers.RegisterHandler).Methods("POST", "OPTIONS")
	auth.HandleFunc("/login", handlers.LoginHandler).Methods("POST", "OPTIONS")
	auth.HandleFunc("/refresh", handlers.LoginHandler).Methods("POST", "OPTIONS")

	// Protected routes
	protected := r.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware)
	protected.HandleFunc("/chat/send", func(w http.ResponseWriter, r *http.Request) {
		handlers.SendMessage(hub, w, r)
	}).Methods("POST", "OPTIONS")
	protected.HandleFunc("/user", handlers.GetUserDetails).Methods("GET", "OPTIONS")
	protected.HandleFunc("/logout", handlers.LogoutHandler).Methods("POST")

	sseRouter := r.PathPrefix("/api").Subrouter()
	sseRouter.Use(middleware.SSEAuthMiddleware)
	sseRouter.HandleFunc("/chat/stream", func(w http.ResponseWriter, r *http.Request) {
		handlers.ServeSSE(hub, w, r)
	}).Methods("GET")

	log.Println("🚀 Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
