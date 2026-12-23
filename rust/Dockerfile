FROM rust:1.75-slim AS builder
ARG BUILD_TIMESTAMP=unknown
ENV BUILD_TIME=${BUILD_TIMESTAMP}
WORKDIR /app
COPY . .
RUN cargo build --release

FROM debian:bookworm-slim
ARG BUILD_TIMESTAMP=unknown
ENV BUILD_TIMESTAMP=${BUILD_TIMESTAMP}
WORKDIR /app
COPY --from=builder /app/target/release/deplogram-test-rust /app/server
EXPOSE 8080
ENV PORT=8080
CMD ["./server"]
