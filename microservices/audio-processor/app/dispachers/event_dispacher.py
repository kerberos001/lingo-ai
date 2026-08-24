from app.handlers.audio_processor_handler import audio_registry

class EventDispatcher:
    def dispatch(self, payload: dict):
        event_type = payload.get("event_type", "process_audio")
        try:
            audio_registry.dispatch(event_type, payload)
        except ValueError as err:
            print(f"[Dispatcher Error] {err}")