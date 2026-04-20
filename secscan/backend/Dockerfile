FROM golang:1.22-alpine AS builder

WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/. .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/secscan-backend .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 appuser
USER appuser
WORKDIR /app

COPY --from=builder /out/secscan-backend /app/secscan-backend

EXPOSE 8080

ENTRYPOINT ["/app/secscan-backend"]
