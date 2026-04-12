package events

import (
	"context"
	"encoding/json"
	"log"
	"time"
	"xyliving-be/shared/contracts"
	"xyliving-be/shared/messaging"
)

type AuthEventPublisher struct {
	rabbitmq *messaging.RabbitMQ
}

func NewAuthEventPublisher(rabbitmq *messaging.RabbitMQ) *AuthEventPublisher {
	return &AuthEventPublisher{
		rabbitmq: rabbitmq,
	}
}

func (p *AuthEventPublisher) PublishAccountCreated(ctx context.Context, userID string, email string, token string) error {
	
	payload := messaging.SendTokenViaEmail{
		UserID:          userID,
		Email:           email,
		ActivationToken: token,
	}

	event := contracts.AmqpMessage{
		Event:     contracts.AccountRegistered,
		Timestamp: time.Now().Unix(),
		Data:      payload,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.rabbitmq.PublishMessage(ctx, contracts.AccountRegistered, messaging.AuthExchange, body)
}

func (p *AuthEventPublisher) PublishResetPasswordRequest(ctx context.Context, userID string, email string, token string) error {
	
	log.Printf("rest pw: %v %v",token, email)
	payload := messaging.SendTokenViaEmail{
		UserID:          userID,
		Email:           email,
		ActivationToken: token,
	}

	event := contracts.AmqpMessage{
		Event:     contracts.ResetPassword,
		Timestamp: time.Now().Unix(),
		Data:      payload,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.rabbitmq.PublishMessage(ctx, contracts.ResetPassword, messaging.AuthExchange, body)
}
