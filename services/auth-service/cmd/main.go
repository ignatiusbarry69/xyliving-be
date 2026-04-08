package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"xyliving-be/services/auth-service/internal/config"
	"xyliving-be/services/auth-service/internal/events"
	grpcClient "xyliving-be/services/auth-service/internal/infrastructure/grpc"
	"xyliving-be/services/auth-service/internal/infrastructure/repository"
	"xyliving-be/services/auth-service/internal/service"
	"xyliving-be/services/auth-service/pkg/types"
	"xyliving-be/shared/messaging"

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
//	publisher, err := messaging.NewRabbitMQPublisher(rabbitURL)
//	if err != nil {
//		log.Println("RabbitMQ not available, running without events:", err)
//		publisher = nil
//	}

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
		//publisher,
		jwtManager,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		<-sigCh
		cancel()
	}()

	lis, _ := net.Listen("tcp", rpcPort)
	if err != nil {
		log.Fatalf("failed to listen: %v",err)
	}
	
	rabbitmq, err := messaging.NewRabbitMQ(rabbitURL)
	if err != nil {
		log.Fatal(err)
	}
	defer rabbitmq.Close()

	log.Println("Starting RabbitMQ connection")
	
	publisher := events.NewAuthEventPublisher(rabbitmq)

	s := grpc.NewServer()
	grpcClient.NewAuthHandler(s, authSvc,publisher)
	reflection.Register(s)
	log.Println("auth service running on "+rpcPort)

	go func() {
		if err := s.Serve(lis); err != nil {
			log.Printf("failed to serve: %v",err)
			cancel()
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down the server...")
	s.GracefulStop()
}
