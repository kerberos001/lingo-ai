import os
import json
import redis

# Importación absoluta desde el paquete 'app'
from app.dispachers.event_dispacher import EventDispatcher

def start_consumer():
    redis_host = os.getenv("REDIS_HOST", "lingo-redis")
    redis_port = int(os.getenv("REDIS_PORT", 6379))
    queue_name = os.getenv("REDIS_QUEUE", "audio_processing_queue")

    print(f"[Consumer] Intentando conectar a Redis en {redis_host}:{redis_port}...")
    
    r = redis.Redis(host=redis_host, port=redis_port, db=0)
    dispatcher = EventDispatcher()

    print(f"[Consumer] Escuchando la cola '{queue_name}'...")

    while True:
        try:
            _, message = r.blpop(queue_name)
            payload = json.loads(message.decode('utf-8'))
            dispatcher.dispatch(payload)
        except Exception as e:
            print(f"[Consumer Error] Error al procesar evento: {e}")

if __name__ == "__main__":
    start_consumer()