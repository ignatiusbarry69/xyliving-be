package messaging

import (
	"encoding/json"
	"log"
	"time"
	contracts "xyliving-be/shared/contracts/amqp"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQPublisher struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewRabbitMQPublisher(url string) (*RabbitMQPublisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// Exchange (system-level)
	err = ch.ExchangeDeclare(
		"user.events",
		"topic",
		true,  // durable
		false, // auto-delete
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	//	// TEMP: debug queue (remove when mailer exists)
	//	_, err = ch.QueueDeclare(
	//		"mailer.user.registered",
	//		true,
	//		false,
	//		false,
	//		false,
	//		nil,
	//	)
	//	if err != nil {
	//		return nil, err
	//	}
	//
	//	err = ch.QueueBind(
	//		"mailer.user.registered",
	//		contracts.UserRegistered,
	//		"user.events",
	//		false,
	//		nil,
	//	)
	//	if err != nil {
	//		return nil, err
	//	}

	return &RabbitMQPublisher{
		conn: conn,
		ch:   ch,
	}, nil
}

func (p *RabbitMQPublisher) PublishUserRegistered(userID, email, token string) error {
	payload := contracts.UserRegisteredData{
		UserID:          userID,
		Email:           email,
		ActivationToken: token,
	}

	event := contracts.EventEnvelope{
		Event:     contracts.UserRegistered,
		Timestamp: time.Now().Unix(),
		Data:      payload,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = p.ch.Publish(
		"user.events",
		contracts.UserRegistered,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
		},
	)

	if err != nil {
		log.Println("publish failed:", err)
		return err
	}

	return nil
}
