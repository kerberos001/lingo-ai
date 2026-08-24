FROM python:3.11-slim

WORKDIR /app

ENV PYTHONPATH=/app

RUN pip install --no-cache-dir \
    --trusted-host pypi.org \
    --trusted-host pypi.python.org \
    --trusted-host files.pythonhosted.org \
    redis \
    pika \
    google-genai

COPY . .

CMD ["python", "-m", "app.services.redis_consumer"]