FROM golang:1.24.5-bookworm AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp .

FROM alpine:edge AS runtime
WORKDIR /app
COPY --from=builder /app/myapp .
RUN chmod +x myapp
RUN apk --no-cache add ca-certificates tzdata

EXPOSE 8000
CMD ["./myapp"]