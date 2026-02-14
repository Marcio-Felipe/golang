package main

import (
	"log"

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

	// Register the consumer
	messages, err := channel.Consume(
		queue.Name,
		"",
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		log.Fatal("Failed to register consumer:", err)
	}

	log.Println("Waiting for messages...")

	// Block forever
	blocker := make(chan struct{})

	go func() {
		for message := range messages {
			log.Printf("Message received: %s", message.Body)
		}
	}()

	<-blocker
}
