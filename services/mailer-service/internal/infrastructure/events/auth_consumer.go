package events

import (
	"context"
	"encoding/json"
	"log"
	"xyliving-be/shared/contracts"
	"xyliving-be/shared/messaging"

	"github.com/rabbitmq/amqp091-go"
)

type authConsumer struct {
	rabbitmq *messaging.RabbitMQ
}

func NewAuthConsumer(rabbitmq *messaging.RabbitMQ) *authConsumer {
	return &authConsumer{
		rabbitmq: rabbitmq,
	}
}

func (c *authConsumer) Listen(handler *AuthHandler) error {
	return c.rabbitmq.ConsumeMessages(messaging.ActivateAccountQueue, func(ctx context.Context, msg amqp091.Delivery) error {

		var envelope contracts.AmqpMessage

		if err := json.Unmarshal(msg.Body, &envelope); err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			return err
		}
		
		switch event:=envelope.Event; event {
		case contracts.AccountRegistered :
			log.Printf("register account event consumed")
			handler.HandleUserRegistered(envelope)
		default:
			log.Printf("unknown event consumed")
		}

		return nil
	})
}
