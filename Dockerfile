# Etapa 1: compilar frontend React + Vite
FROM node:20-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Etapa 2: compilar API Go
FROM golang:alpine AS backend-builder
ENV GOTOOLCHAIN=auto
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/lugano ./cmd/api

# Etapa 3: imagen final ligera
FROM alpine:3.21
RUN apk add --no-cache ca-certificates postgresql-client tzdata
WORKDIR /app/backend

COPY --from=backend-builder /app/lugano ./lugano
COPY --from=backend-builder /app/backend/internal/platform/db/migrations ./internal/platform/db/migrations
COPY --from=frontend-builder /app/frontend/dist ../frontend/dist
COPY scripts/docker-entrypoint.sh ./docker-entrypoint.sh
RUN sed -i 's/\r$//' ./docker-entrypoint.sh && chmod +x ./docker-entrypoint.sh

EXPOSE 8786
ENTRYPOINT ["./docker-entrypoint.sh"]
