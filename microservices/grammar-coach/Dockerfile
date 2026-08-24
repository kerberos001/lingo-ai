# --- Stage 1: Build ---
FROM rust:1-bookworm AS builder

WORKDIR /app

COPY Cargo.toml Cargo.lock ./
COPY vendor ./vendor
COPY .cargo .cargo
COPY src ./src

RUN cargo build --release --offline

# --- Stage 2: Runtime ---
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates libssl3 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /root/
COPY --from=builder /app/target/release/grammar_coach .

CMD ["./grammar_coach"]
