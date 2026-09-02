package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/harshal5-dev/go-projects/go-rabbitmq/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQConsumer struct {
	channel *amqp.Channel
	queue   string
	sender  rabbitmq.Sender
}

func NewRabbitMQConsumer(conn *amqp.Connection, queueName string, sender rabbitmq.Sender) (*RabbitMQConsumer, error) {
	if sender == nil {
		return nil, errors.New("mail sender is required")
	}

	channel, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("open RabbitMQ channel: %w", err)
	}

	queueName = rabbitmq.NormalizeQueueName(queueName)
	if err := rabbitmq.DeclareMailQueue(channel, queueName); err != nil {
		_ = channel.Close()
		return nil, err
	}

	if err := channel.Qos(1, 0, false); err != nil {
		_ = channel.Close()
		return nil, fmt.Errorf("configure rabbitMQ qos: %w", err)
	}

	return &RabbitMQConsumer{
		channel: channel,
		queue:   queueName,
		sender:  sender,
	}, nil
}

func (consumer *RabbitMQConsumer) start(ctx context.Context) error {
	deliveries, err := consumer.channel.Consume(
		consumer.queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume RabbitMQ mail queue: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return nil
			}

		}
	}
}

// func main() {
// 	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
// 	failOnError(err, "failed to connect ")
// 	defer conn.Close()

// 	ch, err := conn.Channel()
// 	failOnError(err, "Failed to open a channel")
// 	defer ch.Close()

// 	q, err := ch.QueueDeclare(
// 		"hello",
// 		true,
// 		false,
// 		false,
// 		false,
// 		nil,
// 	)
// 	failOnError(err, "Failed to declare a queue")

// 	msgs, err := ch.Consume(
// 		q.Name,
// 		"",
// 		true,
// 		false,
// 		false,
// 		false,
// 		nil,
// 	)

// 	failOnError(err, "Failed to register a consumer")

// 	var forever chan struct{}

// 	go func() {
// 		for d := range msgs {
// 			log.Printf("Received a message: %s", d.Body)
// 			// forever<-d.Body
// 		}
// 	}()

// 	log.Printf("[*] Waiting for messages. To exit press CTRL + C")
// 	<-forever
// }

// func failOnError(err error, msg string) {
// 	if err != nil {
// 		log.Fatalf("%s: %s", msg, err)
// 	}
// }
