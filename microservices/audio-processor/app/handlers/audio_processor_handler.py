import base64
from app.common.registry import HandlerRegistry
from app.services.gemini_service import GeminiService
from app.services.publisher_mq import PublisherMq

# Instanciar el registro aquí directamente
audio_registry = HandlerRegistry(name="AudioProcessorRegistry")
gemini_service = GeminiService()
publisher_mq = PublisherMq()

def extract_audio_bytes_from_multipart(raw_bytes: bytes) -> tuple[bytes, str]:
    header_end = raw_bytes.find(b"\r\n\r\n")
    if header_end == -1:
        return raw_bytes, "audio/webm"

    header_text = raw_bytes[:header_end].decode("utf-8", errors="ignore")
    mime_type = "audio/webm"
    if "audio/mp4" in header_text or "mp4" in header_text:
        mime_type = "audio/mp4"
    elif "audio/ogg" in header_text or "ogg" in header_text:
        mime_type = "audio/ogg"

    audio_data = raw_bytes[header_end + 4:]
    boundary_idx = audio_data.rfind(b"\r\n--")
    if boundary_idx != -1:
        audio_data = audio_data[:boundary_idx]

    return audio_data, mime_type


@audio_registry.register("process_audio")
def handle_process_audio(payload: dict):
    job_id = payload.get("job_id")
    audio_base64 = payload.get("audio_base64")

    if not audio_base64:
        print(f"[Handler Warning] No se encontraron datos para Job ID: {job_id}")
        return

    print(f"[Handler] Decodificando audio para Job ID: {job_id}...")

    try:
        decoded_raw_bytes = base64.b64decode(audio_base64)
        clean_audio_bytes, mime_type = extract_audio_bytes_from_multipart(decoded_raw_bytes)

        print(f"[Handler] Audio extraído ({len(clean_audio_bytes)} bytes | MIME: {mime_type})")
        print(f"[Handler] Enviando a Gemini...")

        transcription = gemini_service.transcribe_audio(clean_audio_bytes, mime_type=mime_type)

        print("\n==================================================")
        print(f"TRANSCRIPCIÓN COMPLETA (Job ID: {job_id}):")
        print(transcription)
        data = {"job_id": job_id, "msg": transcription}
        publisher_mq.send_message(routing_key='transcription', payload=data)
        print("==================================================\n")

    except Exception as e:
        print(f"[Handler Error] Error procesando el audio: {e}")