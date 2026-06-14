package event_handler

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/devfullcycle/20-clean-arch/pkg/events"
	amqp "github.com/rabbitmq/amqp091-go"
)

// OrderCreatedHandler listens to order created events and publishes them to RabbitMQ.
type OrderCreatedHandler struct {
	Channel *amqp.Channel
}

// NewOrderCreatedHandler initializes a new OrderCreatedHandler.
func NewOrderCreatedHandler(channel *amqp.Channel) *OrderCreatedHandler {
	return &OrderCreatedHandler{Channel: channel}
}

// Handle serializes the event payload to JSON and publishes it to the AMQP broker.
func (h *OrderCreatedHandler) Handle(event events.Event, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("OrderCreatedHandler: Processing event '%s'\n", event.GetName())

	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		fmt.Printf("OrderCreatedHandler error: failed to marshal payload: %v\n", err)
		return
	}

	err = h.Channel.Publish(
		"amq.direct", // exchange
		"",           // routing key
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        payloadBytes,
		},
	)
	if err != nil {
		fmt.Printf("OrderCreatedHandler error: failed to publish message to RabbitMQ: %v\n", err)
		return
	}

	fmt.Println("OrderCreatedHandler: Message successfully published to RabbitMQ.")
}
