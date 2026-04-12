package messaging

import (
	"context"
	"fmt"
	"log"
	"time"
	"xyliving-be/shared/contracts"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	AuthExchange = "auth.exchange"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	url     string
}

func NewRabbitMQ(uri string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create channel: %v", err)
	}

	rmq := &RabbitMQ{
		conn:    conn,
		channel: ch,
		url:	uri,
	}

	if err := rmq.setupExchangesAndQueues(); err != nil {
		// Clean up if setup fails
		rmq.Close()
		return nil, fmt.Errorf("failed to setup exchanges and queues: %v", err)
	}

	return rmq, nil
}

type MessageHandler func(context.Context, amqp.Delivery) error

func (r *RabbitMQ) ConsumeMessages(queueName string, handler MessageHandler) {
	go func() {
		for {
			err := r.consumeLoop(queueName, handler)
			log.Println("⚠️ consumer stopped, retrying...", err)

			time.Sleep(3 * time.Second)
		}
	}()
}

func (r *RabbitMQ) consumeLoop(queueName string, handler MessageHandler) error {
	if r.conn == nil || r.conn.IsClosed() || r.channel == nil {
		if err := r.reconnect(); err != nil {
			return err
		}
	}

	err := r.channel.Qos(1, 0, false)
	if err != nil {
		return err
	}

	msgs, err := r.channel.Consume(
		queueName,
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

	ctx := context.Background()

	for msg := range msgs {
		if err := handler(ctx, msg); err != nil {
			log.Printf("ERROR handling message: %v", err)
			_ = msg.Nack(false, false)
			continue
		}

		_ = msg.Ack(false)
	}

	return fmt.Errorf("consumer channel closed")
}

func (r *RabbitMQ) reconnect() error {
	conn, err := amqp.Dial(r.url)
	if err != nil {
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}

	r.conn = conn
	r.channel = ch
	if err := r.setupExchangesAndQueues(); err != nil {
		return err
	}
	log.Println("✅ RabbitMQ reconnected")
	return nil
}
func (r *RabbitMQ) PublishMessage(ctx context.Context, routingKey string, exchange string, message []byte) error {
	if r.conn == nil || r.conn.IsClosed() || r.channel == nil {
		if err := r.reconnect(); err != nil {
			return err
		}
	}

	err := r.channel.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         message,
			DeliveryMode: amqp.Persistent,
		},
	)

	if err != nil {
		log.Println("⚠️ publish failed, reconnecting...", err)

		if err := r.reconnect(); err != nil {
			return err
		}

		// retry once
		return r.channel.PublishWithContext(
			ctx,
			exchange,
			routingKey,
			false,
			false,
			amqp.Publishing{
				ContentType:  "application/json",
				Body:         message,
				DeliveryMode: amqp.Persistent,
			},
		)
	}

	return nil
}
func (r *RabbitMQ) setupExchangesAndQueues() error {
err := r.channel.ExchangeDeclare(
		AuthExchange, // name
		"topic",      // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare exchange: %s: %v", AuthExchange, err)
	}

	if err := r.declareAndBindQueue(
		TriggerMailerQueue, 
		[]string{
			contracts.ResetPassword,
			contracts.AccountRegistered,
		},
		AuthExchange,
	); err != nil {
		return err
	}

	return nil
}

func (r *RabbitMQ) declareAndBindQueue(queueName string, messageTypes []string, exchange string) error {
	q, err := r.channel.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		log.Fatal(err)
	}
for _, msg := range messageTypes {
		if err := r.channel.QueueBind(
			q.Name,   // queue name
			msg,      // routing key
			exchange, // exchange
			false,
			nil,
		); err != nil {
			return fmt.Errorf("failed to bind queue to %s: %v", queueName, err)
		}
	}
	return nil
}

func (r *RabbitMQ) Close() {
	if r.conn != nil {
		r.conn.Close()
	}
	if r.channel != nil {
		r.channel.Close()
	}
}
