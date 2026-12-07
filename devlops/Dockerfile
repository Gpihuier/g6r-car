FROM node:18.20.8 AS frontend
WORKDIR /src
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27.4-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY migrations migrations
RUN CGO_ENABLED=0 go build -trimpath -o /car ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D garage
WORKDIR /app
COPY --from=backend /car /app/car
COPY --from=frontend /src/dist ./web/dist
COPY configs configs
COPY assets assets
RUN mkdir -p runtime/uploads && chown -R garage runtime
USER garage
EXPOSE 8080
ENTRYPOINT ["/app/car"]
