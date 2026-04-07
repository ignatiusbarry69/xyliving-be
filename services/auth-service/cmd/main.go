package main

import (
	"database/sql"
	"log"
	"net"
	"os"
	"xyliving-be/services/auth-service/internal/config"
	cligrpc "xyliving-be/services/auth-service/internal/infrastructure/grpc"
	"xyliving-be/services/auth-service/internal/infrastructure/messaging"
	"xyliving-be/services/auth-service/internal/infrastructure/repository"
	"xyliving-be/services/auth-service/internal/service"
	"xyliving-be/services/auth-service/pkg/types"
	authv1 "xyliving-be/shared/proto/auth/v1"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

)

func main() {
	
	cfg := config.Load()
	rpcPort := cfg.RpcPort
	dbURL := cfg.DbUrl
	rabbitURL := cfg.MqUrl
	jwtSecret := cfg.JwtSecret
	
	log.Println(os.Getenv(dbURL))
	publisher, err := messaging.NewRabbitMQPublisher(rabbitURL)
	if err != nil {
		log.Println("RabbitMQ not available, running without events:", err)
		publisher = nil
	}

	db, err := sql.Open("postgres", dbURL)

	if err != nil {
		log.Fatal(err)
	}

	jwtManager := types.NewJWTManager(jwtSecret)
	userRepo := repository.NewUserRepository(db)
	identityRepo := repository.NewIdentityRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	verificationRepo := repository.NewVerificationTokenRepository(db)

	authSvc := service.NewAuthService(
		userRepo,
		identityRepo,
		refreshRepo,
		roleRepo,
		verificationRepo,
		publisher,
		jwtManager,
	)
	handler := cligrpc.NewAuthHandler(authSvc)

	lis, _ := net.Listen("tcp", rpcPort)
	s := grpc.NewServer()

	authv1.RegisterAuthServiceServer(s, handler)

	reflection.Register(s)
	log.Println("auth service running on "+rpcPort)
	s.Serve(lis)
}
