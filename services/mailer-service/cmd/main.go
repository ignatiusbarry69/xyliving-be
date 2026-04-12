package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"xyliving-be/services/mailer-service/internal/config"
	"xyliving-be/services/mailer-service/internal/infrastructure/events"
	"xyliving-be/services/mailer-service/internal/service"
	"xyliving-be/services/mailer-service/internal/infrastructure/smtp"
	"xyliving-be/shared/messaging"
)

func main() {

	cfg := config.Load()
	rabbitURL := cfg.MqUrl
	log.Printf("rmqurl: "+rabbitURL)
	
	smtpClient := smtp.NewSMTPClient(
		"smtp.gmail.com",
		465,
		cfg.SmtpUsername,
		cfg.SmtpPassword,
		cfg.SmtpFrom,
	)
	mailService := service.NewMailerService(smtpClient,cfg.FeUrl)
	authHandler := events.NewAuthHandler(mailService)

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
		consumer.Listen(authHandler) 
	}()

	<-ctx.Done()
	log.Println("Shutting down the server...")
}
