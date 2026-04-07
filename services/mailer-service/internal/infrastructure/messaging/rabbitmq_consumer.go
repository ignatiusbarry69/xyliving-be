package messaging

import (
	"log"
	contracts "xyliving-be/shared/contracts/amqp"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewConsumer(url string) (*Consumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	return &Consumer{
		conn: conn,
		ch:   ch,
	}, nil
}

func (c *Consumer) Setup() error {
	// exchange must exist (safe to redeclare)
	err := c.ch.ExchangeDeclare(
		"user.events",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// mailer queue
	_, err = c.ch.QueueDeclare(
		"mailer.user.registered",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	return c.ch.QueueBind(
		"mailer.user.registered",
		contracts.UserRegistered,
		"user.events",
		false,
		nil,
	)
}

func (c *Consumer) Consume(handler func([]byte) error) error {
	msgs, err := c.ch.Consume(
		"mailer.user.registered",
		"",
		false, 
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	log.Println("Mailer consuming...")

	for msg := range msgs {
		err := handler(msg.Body)

		if err != nil {
			log.Println("handler error:", err)

			//  DO NOT ACK → message stays or can be retried
			msg.Nack(false, true) // requeue
			continue
		}

		msg.Ack(false)
	}

	return nil
}
