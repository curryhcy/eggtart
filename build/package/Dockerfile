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

# Stage 2: Runtime（Ubuntu 24.04 LTS，提供更新 glibc，避免 GLIBC_2.38 符号缺失）
FROM ubuntu:24.04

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
    LD_LIBRARY_PATH=/usr/local/lib:/usr/lib/x86_64-linux-gnu:/usr/lib/aarch64-linux-gnu:/lib/x86_64-linux-gnu:/lib/aarch64-linux-gnu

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
    obs="$(find /usr/lib /lib -maxdepth 3 \( -name 'libopenblas.so.0' -o -name 'libopenblas.so' \) 2>/dev/null | head -n1)"; \
    [ -n "$obs" ]; \
    for d in /usr/lib/x86_64-linux-gnu /usr/lib/aarch64-linux-gnu /lib/x86_64-linux-gnu /lib/aarch64-linux-gnu; do \
      [ -d "$d" ] || continue; \
      ln -sf "$obs" "$d/libblas.so.3"; \
      ln -sf "$obs" "$d/libcblas.so.3"; \
      ln -sf "$obs" "$d/liblapack.so.3"; \
    done; \
    echo /usr/local/lib >/etc/ld.so.conf.d/usr-local.conf; \
    ldconfig \
    && rm -rf /var/lib/apt/lists/*

# Set timezone
RUN ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

# 可选：导入仓库内自定义 CA 证书（将 *.crt 放到 build/package/certs/）
COPY build/package/certs/ /usr/local/share/ca-certificates/custom/
RUN set -eux; \
    if ls /usr/local/share/ca-certificates/custom/*.crt >/dev/null 2>&1; then \
      update-ca-certificates; \
    else \
      echo "no custom CA certs found, skip update-ca-certificates"; \
    fi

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

# builder 侧（golang:1.25）编译出来的 dlib/cgo 可能依赖更新的 libstdc++ 符号（如 GLIBCXX_3.4.32），
# 这里一并复制运行期需要的 C++ 运行时，避免 runtime 基础镜像版本偏低导致启动失败。
COPY --from=builder /usr/lib/x86_64-linux-gnu/libstdc++.so.6* /usr/local/lib/
COPY --from=builder /lib/x86_64-linux-gnu/libgcc_s.so.1 /usr/local/lib/
COPY --from=builder /usr/lib/x86_64-linux-gnu/libgfortran.so.5* /usr/local/lib/

# 兜底拷贝 BLAS/OpenBLAS/LAPACK，避免运行时镜像源差异导致缺库。
COPY --from=builder /usr/lib/x86_64-linux-gnu/libopenblas.so* /usr/local/lib/
COPY --from=builder /usr/lib/x86_64-linux-gnu/libblas.so* /usr/local/lib/
COPY --from=builder /usr/lib/x86_64-linux-gnu/liblapack.so* /usr/local/lib/

# 装入 libdlib / C++ 运行时 / BLAS 兜底后刷新缓存，并强制提供 .so.3 常用名。
#
# 同理，人脸二进制通常还会依赖 libjpeg.so.62；不同发行版/打包方式有时会缺失对应主版本名，
# 因此这里从 builder 侧直接拷贝 libjpeg.so.62* 并创建软链，确保运行时一定可解析。
COPY --from=builder /usr/lib/x86_64-linux-gnu/libjpeg.so.62* /usr/local/lib/
RUN set -eux; \
    obs=""; \
    for c in /usr/local/lib/libopenblas.so.0 /usr/local/lib/libopenblas.so; do \
      if [ -e "$c" ]; then obs="$c"; break; fi; \
    done; \
    if [ -n "$obs" ]; then \
      ln -sf "$obs" /usr/local/lib/libblas.so.3; \
      ln -sf "$obs" /usr/local/lib/libcblas.so.3; \
      ln -sf "$obs" /usr/local/lib/liblapack.so.3; \
    fi; \
    jpeg=""; \
    jpeg="$(ls -1 /usr/local/lib/libjpeg.so.62* 2>/dev/null | head -n1 || true)"; \
    if [ -n "$jpeg" ]; then \
      if [ "$jpeg" != "/usr/local/lib/libjpeg.so.62" ]; then \
        ln -sf "$jpeg" /usr/local/lib/libjpeg.so.62; \
      fi; \
      for d in /usr/lib/x86_64-linux-gnu /lib/x86_64-linux-gnu; do \
        [ -d "$d" ] || continue; \
        if [ "$jpeg" != "$d/libjpeg.so.62" ]; then \
          ln -sf "$jpeg" "$d/libjpeg.so.62"; \
        fi; \
      done; \
    fi; \
    gfortran="$(ls -1 /usr/local/lib/libgfortran.so.5* 2>/dev/null | head -n1 || true)"; \
    if [ -n "$gfortran" ] && [ "$gfortran" != "/usr/local/lib/libgfortran.so.5" ]; then \
      ln -sf "$gfortran" /usr/local/lib/libgfortran.so.5; \
    fi; \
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