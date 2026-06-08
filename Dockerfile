FROM golang:alpine AS builder
WORKDIR /app_builder
COPY . .
RUN go build -o server ./cmd/server/main.go

FROM scratch
WORKDIR /app
COPY --from=builder /app_builder/server .
CMD ["./server"]
