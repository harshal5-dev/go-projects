package sendrabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/harshal5-dev/go-projects/go-rabbitmq/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQPublisher struct {
	channel   *amqp.Channel
	queue     string
	publishMu sync.Mutex
}

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func NewRabbitMQPublisher(conn *amqp.Connection, queueName string) (*RabbitMQPublisher, error) {
	channel, err := conn.Channel()
	rabbitmq.FailOnError(err, "Failed to create channel")

	queueName = rabbitmq.NormalizeQueueName(queueName)
	if err := rabbitmq.DeclareMailQueue(channel, queueName); err != nil {
		_ = channel.Close()
		return nil, err
	}

	return &RabbitMQPublisher{channel: channel, queue: queueName}, nil
}

func (publisher *RabbitMQPublisher) publish(ctx context.Context, message rabbitmq.Message) error {
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal mail message: %w", err)
	}

	publisher.publishMu.Lock()
	defer publisher.publishMu.Unlock()

	return publisher.channel.PublishWithContext(
		ctx,
		"",
		publisher.queue,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         body,
		},
	)
}

func (publisher *RabbitMQPublisher) Close() error {
	return publisher.channel.Close()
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
// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel()

// 	body := User{Name: "Harshal", Age: 33}

// 	bodyBytes, err := json.Marshal(body)
// 	failOnError(err, "Failed to marshal body")

// 	err = ch.PublishWithContext(ctx, "", q.Name, false, false, amqp.Publishing{
// 		ContentType:  "application/json",
// 		Body:         bodyBytes,
// 		DeliveryMode: amqp.Persistent,
// 	})
// 	failOnError(err, "Failed to publish a message")
// 	log.Printf("[x] sent %s\n", body.Name)

// }

// func failOnError(err error, msg string) {
// 	if err != nil {
// 		log.Fatalf("%s: %s", msg, err)
// 	}
// }
