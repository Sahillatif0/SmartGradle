FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go build -o gradlecache .

FROM alpine:3.19

RUN apk add --no-cache ca-certificates
WORKDIR /app

COPY --from=builder /app/gradlecache /usr/local/bin/
RUN gradlecache --version

EXPOSE 8081

ENTRYPOINT ["gradlecache"]
CMD ["serve", "--port", "8081"]
