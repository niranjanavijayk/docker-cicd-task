# Stage 1: build the Angular app
FROM node:22-alpine AS frontend
WORKDIR /web
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ .
RUN npm run build

# Stage 2: build the Go app
FROM golang:1.25-alpine AS backend
WORKDIR /src
COPY backend/ .
RUN go mod tidy && CGO_ENABLED=0 go build -o /server .

# Stage 3: small final image with only what is needed to run
FROM alpine:3.22
WORKDIR /app
COPY --from=backend /server .
COPY --from=frontend /web/dist/app/browser ./static
# Security: do not run as root
RUN adduser -D appuser
USER appuser
ENV GIN_MODE=release
EXPOSE 5000
HEALTHCHECK CMD wget -qO- http://localhost:5000/health || exit 1
CMD ["./server"]
