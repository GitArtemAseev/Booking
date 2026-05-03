FROM golang:1.25-alpine AS base
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM base AS test

FROM base AS prod
RUN go build -o server ./cmd/server
EXPOSE 8080
CMD ["./server"]
