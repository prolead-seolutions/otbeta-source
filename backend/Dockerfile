FROM golang:1.22-alpine AS builder

WORKDIR /app
RUN apk add --no-cache gcc musl-dev sqlite-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /cdi-api ./cmd/api

FROM alpine:3.20

WORKDIR /app
RUN apk add --no-cache ca-certificates sqlite-libs wget tesseract-ocr poppler-utils

COPY --from=builder /cdi-api /app/cdi-api

EXPOSE 6250
CMD ["/app/cdi-api"]
