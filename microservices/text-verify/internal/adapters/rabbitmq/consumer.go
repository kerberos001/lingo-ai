package rabbitmq

// Consume listens to a queue and returns a read-only channel of byte data
func (r *RabbitMQAdapter) Consume(queueName string) (<-chan []byte, error) {
	_, err := r.channel.QueueDeclare(
		queueName, true, false, false, false, nil,
	)
	if err != nil {
		return nil, err
	}

	msgs, err := r.channel.Consume(
		queueName, "", true, false, false, false, nil,
	)
	if err != nil {
		return nil, err
	}

	out := make(chan []byte)

	// Stream messages out asynchronously
	go func() {
		defer close(out)
		for d := range msgs {
			out <- d.Body
		}
	}()

	return out, nil
}
