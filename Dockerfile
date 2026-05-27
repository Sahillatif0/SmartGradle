FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go build -o smartgradle .

FROM alpine:3.19

RUN apk add --no-cache ca-certificates
WORKDIR /app

COPY --from=builder /app/smartgradle /usr/local/bin/
RUN smartgradle --version

EXPOSE 8081

ENTRYPOINT ["smartgradle"]
CMD ["serve", "--port", "8081"]
