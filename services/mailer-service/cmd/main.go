package main

import (
	"log"
	"os"

	"xyliving-be/services/mailer-service/internal/handler"
	"xyliving-be/services/mailer-service/internal/infrastructure/messaging"
)

func main() {
	rabbitURL := os.Getenv("RABBITMQ_URL")

	consumer, err := messaging.NewConsumer(rabbitURL)
	if err != nil {
		log.Fatal(err)
	}

	if err := consumer.Setup(); err != nil {
		log.Fatal(err)
	}

	userHandler := handler.NewUserHandler()

	err = consumer.Consume(userHandler.HandleUserRegistered)
	if err != nil {
		log.Fatal(err)
	}
}
