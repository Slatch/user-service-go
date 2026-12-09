FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux go build -o /out/app ./cmd

FROM alpine:3.25
RUN adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=builder /out/app .
USER appuser
EXPOSE 8080
CMD ["./app"]