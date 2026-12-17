FROM golang:alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /app ./cmd

FROM alpine

WORKDIR /build

COPY --from=builder /app /app
COPY --from=builder /build/migrations/ /build/migrations/
COPY --from=builder /build/html/ /build/html/

CMD ["/app"]