# Dockerfile for eggtart-go application
# Multi-stage build: Stage 1 - Build, Stage 2 - Runtime

# Stage 1: Build Go application
# 保持官方 golang 镜像不变，它底层是稳定的 Linux 环境，能完美编译动态库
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

# go-face 需要 dlib 头文件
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

# Some Debian variants provide OpenBLAS but not libcblas.so name (symlink fallback).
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

# Stage 2: Runtime（Ubuntu 22.04 LTS，glibc + 人脸/dlib 所需 BLAS/LAPACK 等运行时库）
FROM ubuntu:22.04

# Environment variables
# 加上 DEBIAN_FRONTEND=noninteractive 防止 apt 安装 tzdata 时卡死要求交互
ENV TZ=Asia/Shanghai \
    LANG=C.UTF-8 \
    DEBIAN_FRONTEND=noninteractive \
    APP_NAME=eggtart-go \
    APP_USER=appuser \
    APP_UID=10001 \
    GIN_MODE=release \
    FACE_MODELS_DIR=/app/models \
    LD_LIBRARY_PATH=/usr/local/lib:/usr/lib/x86_64-linux-gnu:/usr/lib/aarch64-linux-gnu

# 运行时依赖：镜像源 + CGO/dlib/OpenBLAS 常见动态库（多装一些，减少缺 .so 启动失败）
# builder（Debian）常链接 libjpeg.so.62；Ubuntu 需 libjpeg62-turbo，仅 libjpeg-turbo8（.so.8）不够
# libcblas / libblas / liblapack：部分镜像源包名不全时用 libopenblas 提供 .so.3 别名
RUN sed -i 's/archive.ubuntu.com/mirrors.aliyun.com/g' /etc/apt/sources.list \
    && sed -i 's/security.ubuntu.com/mirrors.aliyun.com/g' /etc/apt/sources.list \
    && apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates \
        tzdata \
        curl \
        libstdc++6 \
        libgcc-s1 \
        libatomic1 \
        zlib1g \
        libssl3 \
        libexpat1 \
        libgomp1 \
        libquadmath0 \
        libjpeg-turbo8 \
        libjpeg62-turbo \
        libpng16-16 \
        libwebp7 \
        libtiff5 \
        libgif7 \
        libfreetype6 \
        libopenblas0 \
        libblas3 \
        liblapack3 \
        libgfortran5 \
    && set -eux; \
    libdir=""; \
    for d in /usr/lib/x86_64-linux-gnu /usr/lib/aarch64-linux-gnu; do \
      if [ -d "$d" ]; then libdir="$d"; break; fi; \
    done; \
    [ -n "$libdir" ]; \
    if [ ! -e "$libdir/libblas.so.3" ] && [ ! -e "$libdir/libblas.so" ]; then \
      for c in "$libdir/libopenblas.so.0" "$libdir/libopenblas.so"; do \
        if [ -e "$c" ]; then ln -sf "$c" "$libdir/libblas.so.3"; break; fi; \
      done; \
    fi; \
    if [ ! -e "$libdir/libcblas.so.3" ] && [ ! -e "$libdir/libcblas.so" ]; then \
      for c in "$libdir/libopenblas.so.0" "$libdir/libopenblas.so"; do \
        if [ -e "$c" ]; then ln -sf "$c" "$libdir/libcblas.so.3"; break; fi; \
      done; \
    fi; \
    if [ ! -e "$libdir/liblapack.so.3" ] && [ ! -e "$libdir/liblapack.so" ]; then \
      for c in "$libdir/libopenblas.so.0" "$libdir/libopenblas.so"; do \
        if [ -e "$c" ]; then ln -sf "$c" "$libdir/liblapack.so.3"; break; fi; \
      done; \
    fi; \
    ldconfig \
    && rm -rf /var/lib/apt/lists/*

# Set timezone
RUN ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

# Create application user and directories
RUN groupadd -g ${APP_UID} ${APP_USER} \
    && useradd -u ${APP_UID} -g ${APP_USER} -m -s /bin/bash ${APP_USER} \
    && mkdir -p /app/configs /app/logs /app/data /app/models \
    && chown -R ${APP_USER}:${APP_USER} /app

# Copy configuration, binary and models
COPY --from=builder --chown=${APP_USER}:${APP_USER} /app/configs /app/configs
COPY --from=builder --chown=${APP_USER}:${APP_USER} /app/eggtart-go /app/
COPY --from=builder --chown=${APP_USER}:${APP_USER} /app/models /app/models

# builder 里 cmake install 的 libdlib（动态链接 -ldlib 时运行期必需）
COPY --from=builder /usr/local/lib/libdlib.so* /usr/local/lib/

# 再扫一遍 multiarch：用 OpenBLAS 强制提供 blas/cblas/lapack 的 .so.3（避免 ld.so 仍找不到 libblas.so.3）
RUN set -eux; \
    for d in /usr/lib/x86_64-linux-gnu /usr/lib/aarch64-linux-gnu; do \
      [ -d "$d" ] || continue; \
      obs=""; \
      for c in "$d/libopenblas.so.0" "$d/libopenblas.so"; do \
        if [ -e "$c" ]; then obs="$c"; break; fi; \
      done; \
      [ -n "$obs" ] || continue; \
      ln -sf "$obs" "$d/libblas.so.3"; \
      ln -sf "$obs" "$d/libcblas.so.3"; \
      ln -sf "$obs" "$d/liblapack.so.3"; \
    done; \
    echo /usr/local/lib >/etc/ld.so.conf.d/usr-local.conf; \
    ldconfig

# Permissions
RUN chmod +x /app/eggtart-go

# Switch to non-root user
USER ${APP_USER}

WORKDIR /app

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/api/v1/health || exit 1

# Expose port
EXPOSE 8080

# Start the application
ENTRYPOINT ["/app/eggtart-go"]