package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"text-verify/internal/adapters/llm"
	"text-verify/internal/adapters/rabbitmq"
	"text-verify/internal/config"
	"text-verify/internal/domain"
)

func main() {
	cfg := config.LoadConfig()

	broker, err := rabbitmq.NewRabbitMQAdapter(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("Error al inicializar RabbitMQ: %v", err)
	}
	defer broker.Close()

	// 1. Apunta exactamente a la cola de tu imagen
	queueName := "transcription"

	messageStream, err := broker.Consume(queueName)
	if err != nil {
		log.Fatalf("Error al registrar el consumidor: %v", err)
	}

	log.Printf(" [*] Esperando transcripciones en la cola: %s...", queueName)

	forever := make(chan bool)

	go func() {
		for rawPayload := range messageStream {
			// 2. Instanciar la estructura para recibir los datos
			var job domain.TranscriptionJob

			// 3. Deserializar el JSON proveniente de Python
			err := json.Unmarshal(rawPayload, &job)
			if err != nil {
				log.Printf(" [!] Error al parsear JSON erróneo: %v", err)
				continue // Salta al siguiente mensaje si está corrupto
			}

			// 4. Acceder limpiamente a los campos individuales
			log.Printf(" [x] ¡Mensaje Recibido con Éxito!")
			log.Printf("     -> ID del Trabajo: %s", job.JobID)
			log.Printf("     -> Texto Transcrito: %s", job.Msg)

			// Aquí ejecutas tu lógica de verificación de texto
			processTextVerification(broker, job)
		}
	}()

	<-forever
}

func processTextVerification(broker *rabbitmq.RabbitMQAdapter, job domain.TranscriptionJob) {
	log.Printf(" [->] Enviando texto del Job %s al LLM para verificación...", job.JobID)
	
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		log.Print(" [!] Falta la variable OPENROUTER_API_KEY; se omite la verificación")
		return
	}
	client := llm.NewOpenRouterClient(apiKey, "moonshotai/kimi-k3") 

	ctx := context.Background()
	
	prompt := fmt.Sprintf(
		`Analiza la transcripción adjunta y genera una respuesta estructurada estrictamente en formato JSON que cumpla con la interfaz TypeScript 'LingoApiResponse'.
### REGLAS DE FORMATO:
1. Devuelve EXCLUSIVAMENTE el objeto JSON.
2. No incluyas texto explicativo, introducciones ni bloques de código Markdown (no uses json).
3. Si el idioma detectado en la transcripción NO es inglés, el array 'grammarErrors' debe quedar vacío, pero el resto de los campos deben llenarse normalmente.
4. Genera IDs únicos aleatorios de tipo string (ej. "err_1", "msg_1") para los campos que lo requieran.

### ESQUEMA JSON REQUERIDO:
{
  "messages": [
    {
      "id": "string (ID único)",
      "sender": "user",
      "timestamp": "string (ISO 8601 string actual)",
      "type": "text", 
      "text": "La transcripción limpia y completa tal cual como la dijo el usuario (sin corregir todavía)",
      "audioUrl": "string (Deja esto como una cadena vacía o una URL simulada si aplica)"
    }
  ],
  "grammarErrors": [
    {
      "id": "string (ID único)",
      "originalText": "El fragmento o palabra exacta con el error detectado en la transcripción",
      "correction": "La versión corregida del fragmento o palabra de la transcripción",
      "source": "audio"
    }
  ],
  ##el progreso es de avance general de A1 a C2 y las respuestas deben ser en español
  "progress": { 
    "tip": "Un consejo gramatical corto en español basado en los errores encontrados (ej. 'Recuerda usar la S en la tercera persona').",
    "feedback": "Feedback motivacional corto sobre la pronunciación o gramática de esta transcripción específica.",
    "achievement": "Nombre de un logro desbloqueado o frase de felicitación (ej. '¡Primer audio enviado!').",
    "progressPercentage": (1 al 100 evaluando los errores donde 1 es A1 y 100 es C2 en nivel de ingles)
  }
}

### TRANSCRIPCIÓN A PROCESAR:
"[%s]"`, job.Msg)
	

	fmt.Println("Enviando petición a OpenRouter...")
	respuesta, err := client.Complete(ctx, prompt)
	if err != nil {
		log.Printf(" [!] Error llamando al LLM para el Job %s: %v", job.JobID, err)
		return
	}

	fmt.Println("\n--- Respuesta del Modelo ---")
	fmt.Println(respuesta)

	// Publish the raw JSON string directly to the downstream queue
    outputQueue := "verification_results"
    err = broker.Publish(outputQueue, []byte(respuesta))
    if err != nil {
        log.Printf(" [!] Error al publicar el resultado del Job %s en RabbitMQ: %v", job.JobID, err)
        return
    }

    log.Printf(" [✓] Resultado del Job %s publicado exitosamente en la cola '%s'", job.JobID, outputQueue)
}
