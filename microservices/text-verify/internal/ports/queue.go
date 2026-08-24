package ports

// QueueProvider defines the contract for interacting with the message broker.
type QueueProvider interface {
	Publish(queueName string, body []byte) error
	Consume(queueName string) (<-chan []byte, error)
	Close() error
}
