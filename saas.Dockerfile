# Stage 1: Build frontend
FROM node:20-alpine AS frontend-builder
WORKDIR /app/web-frontend
COPY web-frontend/package.json web-frontend/package-lock.json ./
RUN npm ci
COPY web-frontend/ ./
RUN npm run build

# Stage 2: Build Go binary
FROM golang:1.25-alpine AS go-builder
RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend-builder /app/web-frontend/dist ./web-frontend/dist
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/saas ./cmd/saas

# Stage 3: Runtime
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=go-builder /bin/saas ./saas
COPY --from=go-builder /app/web-frontend/dist ./web-frontend/dist
COPY config.docker.yaml ./config.yaml
EXPOSE 8080
CMD ["./saas"]
