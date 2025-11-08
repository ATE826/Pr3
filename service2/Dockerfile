FROM golang:1.25-alpine

WORKDIR /app

COPY . .

RUN go build -o service2 main.go

EXPOSE 8082

CMD ["./service2"]
