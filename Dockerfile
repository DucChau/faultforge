FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /faultforge ./cmd/faultforge

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /faultforge /usr/local/bin/faultforge
COPY faultforge.yaml /etc/faultforge/faultforge.yaml
ENTRYPOINT ["faultforge"]
CMD ["-config", "/etc/faultforge/faultforge.yaml", "-listen", ":9090"]
EXPOSE 9090