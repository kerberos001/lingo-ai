# microservices/audio-processor/app/common/registry.py
from typing import Callable, Any, Dict, Optional

class HandlerRegistry:
    def __init__(self, name: str = "DefaultRegistry"):
        self.name = name
        self._handlers: Dict[str, Callable] = {}

    def register(self, event_type: str):
        """
        Decorador para registrar funciones o métodos como handlers.
        Uso: @registry.register("nombre_evento")
        """
        def decorator(func: Callable) -> Callable:
            if event_type in self._handlers:
                print(f"[Registry Warning] El evento '{event_type}' en {self.name} ya tenía un handler registrado. Será sobrescrito.")
            self._handlers[event_type] = func
            return func
        return decorator

    def get_handler(self, event_type: str) -> Optional[Callable]:
        """Obtiene el handler registrado para un evento determinado."""
        return self._handlers.get(event_type)

    def dispatch(self, event_type: str, payload: dict) -> Any:
        """Ejecuta directamente el handler correspondiente al tipo de evento."""
        handler = self.get_handler(event_type)
        if not handler:
            raise ValueError(f"No existe ningún handler registrado para el evento '{event_type}' en {self.name}.")
        return handler(payload)

    def list_registered_events(self):
        """Devuelve la lista de eventos registrados."""
        return list(self._handlers.keys())