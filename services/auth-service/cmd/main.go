package main

import (
	"database/sql"
	"log"
	"net"
	"os"
	cligrpc "xyliving-be/services/auth-service/internal/infrastructure/grpc"
	"xyliving-be/services/auth-service/internal/infrastructure/repository"
	"xyliving-be/services/auth-service/internal/service"
	"xyliving-be/services/auth-service/pkg/types"
	authv1 "xyliving-be/shared/proto/auth/v1"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	
	"xyliving-be/shared/env"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	jwtSecret := env.GetString("JWT_SECRET","rahasia")
	
	log.Println(os.Getenv(dbURL))

	db, err := sql.Open("postgres", dbURL)

	if err != nil {
		log.Fatal(err)
	}

	jwtManager := types.NewJWTManager(jwtSecret)
	userRepo := repository.NewUserRepository(db)
	identityRepo := repository.NewIdentityRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	roleRepo := repository.NewRoleRepository(db)

	authSvc := service.NewAuthService(
		userRepo,
		identityRepo,
		refreshRepo,
		roleRepo,
		jwtManager,
	)
	handler := cligrpc.NewAuthHandler(authSvc)

	lis, _ := net.Listen("tcp", ":9093")
	s := grpc.NewServer()

	authv1.RegisterAuthServiceServer(s, handler)

	reflection.Register(s)
	log.Println("auth service running on :9093")
	s.Serve(lis)
}
