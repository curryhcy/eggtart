# Dockerfile for eggtart-go application
# Multi-stage build: Stage 1 - Build, Stage 2 - Runtime

# Stage 1: Build Go application
FROM golang:1.25 AS builder

WORKDIR /app

# Set Go environment
ENV GOPROXY=https://goproxy.cn,direct \
    GONOPROXY=git.tianjinzhaofa.cn \
    GONOSUMDB=git.tianjinzhaofa.cn \
    GOPRIVATE=git.tianjinzhaofa.cn \
    GOOS=linux \
    GOARCH=amd64 \
    CGO_ENABLED=1

# dlib/go-face build dependencies (cgo + image libs)
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    cmake \
    pkg-config \
    git \
    ca-certificates \
    libblas-dev \
    libopenblas-dev \
    liblapack-dev \
    libjpeg-dev \
    libpng-dev \
    libwebp-dev \
    libfreetype6-dev \
 && rm -rf /var/lib/apt/lists/*

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# go-face 需要 dlib 头文件（例如 dlib/graph_utils.h）
# 这里使用本地已下载的 third_party 头文件，避免构建时联网 GitHub
RUN mkdir -p /usr/include/dlib \
 && cp -r third_party/dlib/dlib/* /usr/include/dlib/

# Build & install dlib library for linker (-ldlib)
RUN cd /app/third_party/dlib/dlib \
 && mkdir -p build \
 && cd build \
 && cmake .. \
 && cmake --build . -j"$(nproc)" \
 && cmake --install . \
 && ldconfig

# Some Debian variants provide OpenBLAS but not libcblas.so name.
RUN set -eux; \
    arch="$(dpkg-architecture -qDEB_HOST_MULTIARCH)"; \
    cblas="/usr/lib/${arch}/libcblas.so"; \
    if [ ! -e "$cblas" ]; then \
      for candidate in "/usr/lib/${arch}/libopenblas.so" "/usr/lib/${arch}/libblas.so"; do \
        if [ -e "$candidate" ]; then \
          ln -sf "$candidate" "$cblas"; \
          break; \
        fi; \
      done; \
    fi; \
    ldconfig

# Build the application
RUN go build -ldflags="-w -s -X 'main.Version=$(git describe --tags 2>/dev/null || echo v0.0.0)'" \
    -o eggtart-go ./cmd

# Stage 2: Minimal runtime image
FROM alpine:3.18

# Environment variables
ENV TZ=Asia/Shanghai \
    LANG=C.UTF-8 \
    APP_NAME=eggtart-go \
    APP_USER=appuser \
    APP_UID=10001 \
    GIN_MODE=release

# Install dependencies
RUN echo "https://mirrors.aliyun.com/alpine/v3.18/main/" > /etc/apk/repositories \
    && echo "https://mirrors.aliyun.com/alpine/v3.18/community/" >> /etc/apk/repositories \
    && apk add --no-cache \
        ca-certificates \
        tzdata \
        bash \
        curl \
        libstdc++ \
        libjpeg-turbo \
        libpng \
        libwebp \
        freetype \
        libc6-compat \
        && rm -rf /var/cache/apk/*

# Set timezone
RUN ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

# Create application user and directories
RUN addgroup -g ${APP_UID} -S ${APP_USER} \
    && adduser -u ${APP_UID} -S ${APP_USER} -G ${APP_USER} \
    && mkdir -p /app/configs /app/logs /app/data \
    && chown -R ${APP_USER}:${APP_USER} /app

# Copy configuration and binary
COPY --from=builder --chown=${APP_USER}:${APP_USER} /app/configs /app/configs
COPY --from=builder --chown=${APP_USER}:${APP_USER} /app/eggtart-go /app/
COPY --from=builder --chown=${APP_USER}:${APP_USER} /app/models /app/models

# Set permissions
RUN chmod +x /app/eggtart-go

# Switch to non-root user
USER ${APP_USER}

WORKDIR /app

# facecheck model directory
ENV FACE_MODELS_DIR=/app/models

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/api/v1/health || exit 1

# Expose port
EXPOSE 8080

# Start the application
ENTRYPOINT ["/app/eggtart-go"]