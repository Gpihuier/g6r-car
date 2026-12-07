FROM golang:1.27.4-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY pkg pkg
RUN CGO_ENABLED=0 go build -trimpath -o /car ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D garage
WORKDIR /app
COPY --from=backend /car /app/car
COPY configs/app.example.yaml configs/app.example.yaml
RUN mkdir -p runtime/slog && chown -R garage runtime
USER garage
EXPOSE 8080
ENTRYPOINT ["/app/car"]
