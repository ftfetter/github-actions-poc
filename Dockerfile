FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY . /app

RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM scratch AS runner

COPY --from=builder /app/main /main

EXPOSE 8080

ENTRYPOINT ["/main"]
