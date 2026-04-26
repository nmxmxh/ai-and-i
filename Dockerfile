# AI&I Dockerfile
# Multi-stage build for Go backend and React frontend

# ═══════════════════════════════════════════════════════════════════════════════
# Stage 1: Go Build
# ═══════════════════════════════════════════════════════════════════════════════
FROM golang:1.22-alpine AS go-builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum* ./
RUN go mod download

# Copy source code
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/

# Build the server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/server ./cmd/server

# Build the MCP server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/mcp ./cmd/mcp || echo "MCP server not yet implemented"

# ═══════════════════════════════════════════════════════════════════════════════
# Stage 2: Frontend Build
# ═══════════════════════════════════════════════════════════════════════════════
FROM node:20-alpine AS frontend-builder

WORKDIR /app/frontend

# Copy package files first
COPY frontend/package*.json ./
RUN npm ci --legacy-peer-deps || npm install

# Copy frontend source
COPY frontend/ ./

# Build
RUN npm run build || echo "Frontend build skipped - not yet implemented"

# ═══════════════════════════════════════════════════════════════════════════════
# Stage 3: Final Backend Image
# ═══════════════════════════════════════════════════════════════════════════════
FROM alpine:3.19 AS final

RUN apk add --no-cache ca-certificates wget

WORKDIR /app

# Copy binaries
COPY --from=go-builder /bin/server /app/server
COPY --from=go-builder /bin/mcp /app/mcp 2>/dev/null || true

# Create non-root user
RUN adduser -D -u 1000 appuser
USER appuser

EXPOSE 8080 8081

CMD ["/app/server"]

# ═══════════════════════════════════════════════════════════════════════════════
# Stage 4: Final Nginx Image (Frontend)
# ═══════════════════════════════════════════════════════════════════════════════
FROM nginx:1.25-alpine AS final-nginx

# Copy nginx config
COPY docker/nginx.conf /etc/nginx/nginx.conf

# Copy built frontend
COPY --from=frontend-builder /app/frontend/dist /usr/share/nginx/html 2>/dev/null || mkdir -p /usr/share/nginx/html

# Create placeholder index if frontend not built
RUN if [ ! -f /usr/share/nginx/html/index.html ]; then \
    echo '<!DOCTYPE html><html><head><title>AI&I</title></head><body><h1>AI&I - Coming Soon</h1></body></html>' > /usr/share/nginx/html/index.html; \
    fi

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
