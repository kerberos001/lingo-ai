# app/services/gemini_service.py
import os
from google import genai
from google.genai import types

class GeminiService:
    def __init__(self):
        api_key = os.getenv("GEMINI_API_KEY")
        if not api_key:
            raise ValueError("Falta la variable de entorno GEMINI_API_KEY")
        
        self.client = genai.Client(api_key=api_key)

    def transcribe_audio(self, audio_bytes: bytes, mime_type: str = "audio/webm") -> str:
        prompt = "Transcribe el contenido de este audio a texto con precisión."

        try:
            response = self.client.models.generate_content(
                model='gemini-2.5-flash',
                contents=[
                    prompt,
                    types.Part.from_bytes(
                        data=audio_bytes,
                        mime_type=mime_type,
                    )
                ]
            )
            return response.text
        except Exception as e:
            print(f"[GeminiService Error] Error durante la transcripción: {e}")
            raise e