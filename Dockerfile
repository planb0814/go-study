FROM golang:1.25-alpine AS builder

WORKDIR /workspace

ENV GOPROXY=https://goproxy.cn,direct
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o main .

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /workspace/main /app/main
COPY --from=builder /workspace/conf/config.template.yaml /app/conf/config.yaml

EXPOSE 8080

CMD ["/app/main"]
