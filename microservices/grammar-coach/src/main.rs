use std::env;
use lapin::{Connection, ConnectionProperties};

mod models;
mod queue;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // 1. Retrieve the RabbitMQ connection configuration string
    let rabbitmq_url = env::var("RABBITMQ_URL")
        .unwrap_or_else(|_| "amqp://guest:guest@127.0.0.1:5672/%2f".to_string());

    println!("🤖 [GrammarCoach] Connecting to RabbitMQ at: {}", rabbitmq_url);

    // 2. Establish connection to the broker infrastructure
    let connection = Connection::connect(&rabbitmq_url, ConnectionProperties::default()).await?;
    println!("✅ [GrammarCoach] Successfully connected to RabbitMQ!");

    // 3. Open a channel for queue interactions
    let channel = connection.create_channel().await?;

    // 4. Invoke your background consumer to completely resolve the dead_code warnings
    queue::consumer::start_consumer(&channel).await?;

    Ok(())
}
