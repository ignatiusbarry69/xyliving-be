// @title XYLiving API Gateway
// @version 1.0
// @description API Gateway for XYLiving system
// @host localhost:8081
// @BasePath /
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "xyliving-be/services/api-gateway/docs"
	"xyliving-be/services/api-gateway/internal/config"
	"xyliving-be/services/api-gateway/internal/grpcclient"
	"xyliving-be/services/api-gateway/internal/handler"
	"xyliving-be/services/api-gateway/internal/infrastructure/redis"
	"xyliving-be/services/api-gateway/internal/logger"
	"xyliving-be/services/api-gateway/internal/middleware"
	"xyliving-be/services/api-gateway/pkg/types"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	rdb := redis.NewRedis(cfg.RedisAddr)
	jwtSecret := cfg.JWTSecret
	log.Println("JWTscrt: %v",jwtSecret)
	jwtManager := types.NewJWTManager(jwtSecret)
	clients := grpcclient.NewClients()
	authHandler := handler.NewAuthHandler(clients)
	logger.Init()
	defer logger.Log.Sync()
	r := chi.NewRouter()
	// Chi chimw
	r.Use(chimw.RequestID) // important for rate limiting
	r.Use(chimw.RealIP)    // import for rate limiting and analytics and tracing
	r.Use(chimw.Recoverer) // recover from crashes

	r.Use(middleware.LoggingMiddleware)
	r.Use(chimw.Timeout(30 * time.Second))

	// CORS (important for frontend later)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Routes
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Route("/auth", func(r chi.Router) {
		r.Use(middleware.RateLimiter(rdb, 5, time.Minute))
		
		r.Post("/login", authHandler.Login)
		r.Post("/register", authHandler.Register)
		r.Post("/refresh", authHandler.Refresh)
		r.Post("/resend-verification", authHandler.ResendVerification)
		r.Post("/reset-password", authHandler.ResetPassword)

		r.Get("/verify", authHandler.VerifyAccount)

		r.With(middleware.RateLimiter(rdb, 2, time.Minute)).
			Post("/resend-verification", authHandler.ResendVerification)

		//protected route
		r.With(middleware.AuthMiddleware(jwtManager)).
	//		With(middleware.RequireRoles("user")).
			Get("/me", authHandler.GetMe)
	})

	srv := &http.Server{
		Addr:    cfg.AppPort,
		Handler: r,
	}
	
	go func() {
		logger.Log.Info("API Gateway running on :8081")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("server failed", zap.Error(err))
		}
	}()


	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	logger.Log.Info("shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Error("server forced to shutdown", zap.Error(err))
	}

	logger.Log.Info("closing grpc connections")

	if err := clients.Close(); err != nil {
		logger.Log.Error("failed to close grpc connection", zap.Error(err))
	}

	logger.Log.Info("shutdown complete")
}
