package main

import (
	"log"
	"net/http"
	"time"
	"xyliving-be/services/api-gateway/internal/grpcclient"
	"xyliving-be/services/api-gateway/internal/handler"
	"xyliving-be/services/api-gateway/internal/middleware"
	"xyliving-be/services/api-gateway/pkg/types"
	"xyliving-be/shared/env"

	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func main() {
	jwtSecret := env.GetString("JWT_SECRET","rahasia")
	jwtManager := types.NewJWTManager(jwtSecret)
	clients := grpcclient.NewClients()
	authHandler := handler.NewAuthHandler(clients)

	r := chi.NewRouter()
	// Chi chimw
	r.Use(chimw.RequestID) // important for rate limiting
	r.Use(chimw.RealIP)    // import for rate limiting and analytics and tracing
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer) // recover from crashes

	r.Use(chimw.Timeout(30 * time.Second))

	// CORS (important for frontend later)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Routes
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", authHandler.Login)
		r.Post("/register", authHandler.Register)
		r.Post("/refresh", authHandler.Refresh)

		//protected route
		r.With(middleware.AuthMiddleware(jwtManager)).
			With(middleware.RequireRoles("user")).
			Get("/me", authHandler.GetMe)
	})

	log.Println("API Gateway running on :8081")
	http.ListenAndServe(":8081", r)
}
