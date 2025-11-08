# Используем официальный образ Golang для сборки
FROM golang:1.25-alpine

WORKDIR /app

COPY . .

RUN go build -o service1 main.go

EXPOSE 8081

CMD ["./service1"]
