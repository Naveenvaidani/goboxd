FROM golang:1.24

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o goboxd ./cmd/server

EXPOSE 8080

CMD ["./goboxd"]
