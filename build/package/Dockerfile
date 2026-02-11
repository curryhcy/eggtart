# ======================
# Stage 1: Builder
# ======================
FROM golang:1.24-alpine AS builder

WORKDIR /app

# 必要工具（git 用于 describe，可选）
RUN apk add --no-cache git ca-certificates

# Go env（构建期才需要）
ENV GOPROXY=https://goproxy.cn,direct \
    GONOPROXY=git.tianjinzhaofa.cn \
    GONOSUMDB=git.tianjinzhaofa.cn \
    GOPRIVATE=git.tianjinzhaofa.cn \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

# 先 copy mod，利用缓存
COPY go.mod go.sum ./
RUN go mod download

# 再 copy 源码
COPY . .

# 版本号通过 build-arg 注入（比 git describe 稳）
ARG IMAGE_TAG=v0.0.0
RUN go build -trimpath \
    -ldflags="-w -s -X main.Version=${IMAGE_TAG}" \
    -o eggtart-go ./cmd

# ======================
# Stage 2: Runtime
# ======================
FROM alpine:3.18

ENV TZ=Asia/Shanghai \
    LANG=C.UTF-8 \
    APP_USER=appuser \
    APP_UID=10001 \
    GIN_MODE=release

# 只装运行期真正需要的东西
RUN apk add --no-cache ca-certificates tzdata curl \
    && addgroup -S ${APP_USER} \
    && adduser -S -D -H -u ${APP_UID} -G ${APP_USER} ${APP_USER} \
    && mkdir -p /app/configs /app/logs /app/data \
    && chown -R ${APP_USER}:${APP_USER} /app

WORKDIR /app

# 只拷贝最终产物（不会带 go / git / 源码）
COPY --from=builder --chown=${APP_USER}:${APP_USER} /app/eggtart-go /app/eggtart-go
COPY --from=builder --chown=${APP_USER}:${APP_USER} /app/configs /app/configs

USER ${APP_USER}

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -fs http://localhost:8080/api/v1/health || exit 1

ENTRYPOINT ["/app/eggtart-go"]