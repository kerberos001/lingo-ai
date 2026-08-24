import json
import os
import pika


class PublisherMq:

    def __init__(self):
        pass
    
    def send_message(self, routing_key, payload):
        # 1. Establish connection with RabbitMQ server using Docker service names
        # os.getenv falls back to your defaults if environment variables aren't set
        rabbitmq_host = os.getenv('RABBITMQ_HOST', 'lingo-rabbitmq')
        rabbitmq_user = os.getenv('RABBITMQ_USER', 'guest')
        rabbitmq_pass = os.getenv('RABBITMQ_PASS', 'guest')

        credentials = pika.PlainCredentials(rabbitmq_user, rabbitmq_pass)
        parameters = pika.ConnectionParameters(
            host=rabbitmq_host,          # Changed from 'localhost' to support Docker network
            port=5672, 
            virtual_host='/', 
            credentials=credentials,
            heartbeat=600                # Keeps connection alive in Docker environments
        )
        connection = pika.BlockingConnection(parameters)
        channel = connection.channel()

        # 2. Make sure the queue exists (idempotent action)
        channel.queue_declare(queue=routing_key, durable=True)

        # 3. Convert dict payload to valid JSON string string
        message = json.dumps(payload)

        # 4. Publish the message to the default exchange
        channel.basic_publish(
            exchange='',
            routing_key=routing_key,
            body=message,
            properties=pika.BasicProperties(
                delivery_mode=pika.DeliveryMode.Persistent  # Message survives broker restarts
            )
        )
        
        print(f" [x] Sent payload to '{routing_key}'")
        
        # 5. Safely close connection
        connection.close()



