package main

import (
	"context"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	rabbitMQURL = "amqp://guest:guest@localhost:5672/"
	queueName   = "example_queue"
)

func main() {
	// Connect to RabbitMQ
	connection, err := amqp.Dial(rabbitMQURL)

	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer connection.Close()

	// Open a channel
	channel, err := connection.Channel()
	if err != nil {
		log.Fatal("Failed to open a channel:", err)
	}
	defer channel.Close()

	// Declare the queue
	queue, err := channel.QueueDeclare(
		queueName,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		log.Fatal("Failed to declare queue:", err)
	}

	// Context with timeout for publishing
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Publish the message
	err = channel.PublishWithContext(
		ctx,
		"",
		queue.Name,
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte("Hello RabbitMQ with Go 🚀"),
		},
	)
	if err != nil {
		log.Fatal("Failed to publish message:", err)
	}

	log.Println("Message successfully sent!")
}
