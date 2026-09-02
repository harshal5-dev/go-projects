package rabbitmq

import "context"

const DefaultQueueName = "mail.jobs"

const (
	retryHeader        = "x-mail-attempts"
	maxDeliveryAttempt = 3
)

type Message struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type Publisher interface {
	Publish(ctx context.Context, message Message)
}

type Sender interface {
	Send(ctx context.Context, message Message) error
}
