# Stage 1: Build Vue 3 + Inertia + Tailwind assets
FROM node:24-alpine AS frontend
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY vite.config.ts tsconfig.json ./
COPY public ./public
COPY resources ./resources
RUN npm run build

# Stage 2: Build Go binary
FROM golang:1.27-alpine AS backend
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o app .

# Stage 3: Minimal production runtime
FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && \
    mkdir -p /app/storage/logs /app/storage/framework/sessions /app/storage/app/private /app/storage/app/public

COPY --from=backend /app/app ./app
COPY --from=frontend /app/public ./public
COPY docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod +x ./docker-entrypoint.sh

ENV APP_ENV=production
ENV APP_DEBUG=false
ENV TZ=Asia/Jakarta
ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["./docker-entrypoint.sh"]
