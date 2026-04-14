FROM golang:1.23 AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o dynalytics-core ./cmd/server

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/dynalytics-core .
EXPOSE 8080
CMD ["./dynalytics-core"]
