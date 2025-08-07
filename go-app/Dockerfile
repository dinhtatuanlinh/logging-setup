FROM golang:1.24.5-alpine

WORKDIR /app
COPY . .

RUN go build -o main main.go && \
    mkdir -p logs && \
    touch logs/app.log

EXPOSE 8080
CMD ["./main"]