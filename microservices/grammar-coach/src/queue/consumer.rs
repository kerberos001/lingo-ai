use futures_util::stream::StreamExt;
use lapin::{
    options::{BasicAckOptions, BasicConsumeOptions, QueueDeclareOptions},
    types::FieldTable,
    Channel,
};
use crate::models::request::VerificationPayload;


/// Starts the asynchronous RabbitMQ consumer loop
pub async fn start_consumer(channel: &Channel) -> Result<(), Box<dyn std::error::Error>> {
    let queue_name = "verification_results";

    // 1. Declare the queue to ensure it exists. Debe ser durable para coincidir
    //    con la declaración del publicador (text-verify), o RabbitMQ responde 406.
    channel
        .queue_declare(
            queue_name,
            QueueDeclareOptions {
                durable: true,
                ..QueueDeclareOptions::default()
            },
            FieldTable::default(),
        )
        .await?;

    println!("📡 [GrammarCoach] Monitoring queue: '{}'...", queue_name);

    // 2. Start consuming messages from the queue
    let mut consumer = channel
        .basic_consume(
            queue_name,
            "grammar_coach_consumer",
            BasicConsumeOptions::default(),
            FieldTable::default(),
        )
        .await?;

    // 3. The asynchronous processing loop
    while let Some(delivery) = consumer.next().await {
        match delivery {
            Ok(delivery) => {
                // Here is your 'if let' statement, safe inside a function and loop!
                if let Ok(text_payload) = std::str::from_utf8(&delivery.data) {
                    match serde_json::from_str::<VerificationPayload>(text_payload) {
                        Ok(parsed_data) => {
                            println!("\n📥 [NEW PAYLOAD RECEIVED]");
                            println!("User message text: {}", parsed_data.messages[0].text);
                            println!("Found {} grammar errors.", parsed_data.grammar_errors.len());
                            
                            // TODO: Send parsed_data to OpenRouter client here
                           if let Some(first_msg) = parsed_data.messages.first() {
                                println!("User message text: {}", first_msg.text);
                            }


                        }
                        Err(e) => {
                            eprintln!("⚠️ Failed to parse incoming JSON payload: {:?}", e);
                            println!("Raw payload was: {}", text_payload);
                        }
                    }
                }

                // Acknowledge the message to clear it from RabbitMQ broker
                delivery.ack(BasicAckOptions::default()).await?;
            }
            Err(err) => eprintln!("❌ Error while consuming message: {:?}", err),
        }
    }

    Ok(())
}
