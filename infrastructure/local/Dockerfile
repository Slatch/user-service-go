FROM golang:1.27-alpine AS builder

WORKDIR /src

#COPY go.mod go.sum ./
COPY go.mod ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app ./cmd

FROM alpine:3.25
RUN adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=builder /out/app .
USER appuser
EXPOSE 8080
CMD ["./app"]