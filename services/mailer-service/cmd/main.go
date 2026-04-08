package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"xyliving-be/services/mailer-service/internal/config"
	"xyliving-be/services/mailer-service/internal/infrastructure/events"
	"xyliving-be/shared/messaging"
)

func main() {

	cfg := config.Load()
	rabbitURL := cfg.MqUrl
	log.Printf("rmqurl: "+rabbitURL)
	
	authHandler := events.NewAuthHandler()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		<-sigCh
		cancel()
	}()
	
	rabbitmq, err := messaging.NewRabbitMQ(rabbitURL)
	if err != nil {
		log.Fatal(err)
	}
	defer rabbitmq.Close()

	log.Println("Starting RabbitMQ connection")

	consumer := events.NewAuthConsumer(rabbitmq)
	go func() {
		if err := consumer.Listen(authHandler); err != nil {
			log.Fatalf("Failed to listen to the message: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down the server...")
}
