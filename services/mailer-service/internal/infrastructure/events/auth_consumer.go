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

func (c *authConsumer) Listen(handler *AuthHandler) {
	c.rabbitmq.ConsumeMessages(messaging.TriggerMailerQueue, func(ctx context.Context, msg amqp091.Delivery) error {

		var envelope contracts.AmqpMessage

		if err := json.Unmarshal(msg.Body, &envelope); err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			return err
		}

		switch envelope.Event {
		case contracts.AccountRegistered:
			log.Println("register account event consumed")

			if err := handler.HandleUserRegistered(envelope); err != nil {
				return err
			}
		case contracts.ResetPassword:
			log.Println("reset password command consumed")
			if err := handler.HandleResetPassword(envelope); err != nil {
				return err
			}
		default:
			log.Printf("unknown event: %s", envelope.Event)
		}

		return nil
	})
}
