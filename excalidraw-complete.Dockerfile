# Frontend build stage
FROM --platform=$BUILDPLATFORM node:18 AS frontend-builder
WORKDIR /app
# Copy excalidraw submodule
COPY excalidraw/ ./excalidraw/
# Build frontend
RUN cd excalidraw && npm install -g pnpm && pnpm install && cd excalidraw-app && DISABLE_VITE_CHECKER=true pnpm build:app:docker

# Backend build stage
FROM --platform=$BUILDPLATFORM golang:alpine AS backend-builder
RUN apk update && apk add --no-cache git
WORKDIR /app
ARG TARGETOS
ARG TARGETARCH
# Copy Go module files
COPY go.mod go.sum ./
RUN go mod download
# Copy source code
COPY . .
# Copy frontend build output so Go embed can find it
COPY --from=frontend-builder /app/excalidraw/excalidraw-app/build ./frontend/
# Build Go app
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w" -o main .

# Final runtime image
FROM --platform=$TARGETPLATFORM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
# Copy backend binary (already includes embedded frontend files)
COPY --from=backend-builder /app/main .
# Expose port
EXPOSE 3002
CMD ["./main"]
