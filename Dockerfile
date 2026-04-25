FROM golang:1.25-alpine

WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct

COPY . .

RUN go mod tidy

RUN go build -o app

EXPOSE 8080

CMD ["./app"]