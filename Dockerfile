FROM golang:latest

WORKDIR /app

COPY go.* ./

RUN go mod download

COPY . .

RUN go build -o main main.go

ENTRYPOINT [ "go", "run" , "main.go"]
