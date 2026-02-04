# Dockerfile References: https://docs.docker.com/engine/reference/builder/

# We specify the base image we need for our go application
# https://hub.docker.com/_/golang?tab=tags
FROM golang:1.22 AS build

#ENV GOPROXY https://mirrors.aliyun.com/goproxy/
# Set the Current Working Directory inside the container
WORKDIR /go/release

# Copy go mod and sum files
COPY go.mod go.sum ./

ENV GOPROXY https://goproxy.cn,direct
ENV GONOPROXY git.tianjinzhaofa.cn
ENV GONOSUMDB git.tianjinzhaofa.cn
ENV GOPRIVATE git.tianjinzhaofa.cn

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download

# govvv
# RUN go install github.com/ahmetb/govvv

# Copy the source from the current directory to the Working Directory inside the container
COPY . .

# 复制 JS 脚本到构建容器中
# 从项目根目录下的 internal/pkg/user_trajectory/ 复制到构建容器的 js/ 目录
COPY internal/pkg/user_trajectory/ ./js/

# Build the Go app
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-w -s" -o eggtart-go cmd/*.go

# Multi-stage build - final stage
FROM alpine:3.18.2


ENV TZ=Asia/Shanghai LANG="C.UTF-8"

RUN apk add --no-cache alpine-conf && \
    setup-timezone -z Asia/Shanghai

USER root

# 从远程云存储下载 libcrypto.so.1.0.0 和 libssl.so.1.0.0
RUN wget -O /usr/lib/libcrypto.so.1.0.0 "https://commons-1318150703.cos.ap-nanjing.myqcloud.com/openlss/libcrypto.so.1.0.0" && \
    wget -O /usr/lib/libssl.so.1.0.0 "https://commons-1318150703.cos.ap-nanjing.myqcloud.com/openlss/libssl.so.1.0.0" && \
    # 设置库文件权限（确保可执行）
    chmod 755 /usr/lib/libcrypto.so.1.0.0 /usr/lib/libssl.so.1.0.0 && \
    # 创建符号链接（匹配 wkhtmltopdf 依赖的 libssl.so.10 和 libcrypto.so.10）
    ln -s /usr/lib/libssl.so.1.0.0 /usr/lib/libssl.so.10 && \
    ln -s /usr/lib/libcrypto.so.1.0.0 /usr/lib/libcrypto.so.10

# 安装 wkhtmltopdf 及依赖（Alpine 3.18 仓库中的版本兼容）
RUN echo "https://mirrors.aliyun.com/alpine/v3.18/main/" > /etc/apk/repositories \
    && echo "https://mirrors.aliyun.com/alpine/v3.18/community/" >> /etc/apk/repositories

RUN apk add --no-cache \
    # 核心依赖 替代 libssl3
    openssl1.1-compat \
    # 基础字体
    ttf-dejavu \
    # 字体缓存命令
    fontconfig \
    # GCC 运行时库（提供 __gxx_personality_v0 等符号）
    libgcc \
    # C++ 标准库，提供 __cxa_pure_virtual 符号
    libstdc++ \
    # 跨平台的 C 语言工具库
    glib \
    # 图形渲染依赖（精简为必要项）
    libx11 libxrender libxext

# --- 新增 ---
# 在最终镜像中安装 Node.js 和 npm
RUN apk add --no-cache nodejs npm
# 验证安装
RUN node --version && npm --version

# 从腾讯云 COS 下载预编译的二进制文件（内网访问，速度快）
RUN wget -O /usr/local/bin/wkhtmltopdf \
    "https://commons-1318150703.cos.ap-nanjing.myqcloud.com/wkhtmltopdf/wkhtmltopdf-alpine" \
    && chmod +x /usr/local/bin/wkhtmltopdf

RUN wkhtmltopdf --version || echo "ERROR: wkhtmltopdf 安装失败"

# 安装中文字体（解决中文乱码，Alpine 3.18 无现成中文包，需手动下载）
RUN apk add --no-cache fontconfig && mkdir -p /usr/share/fonts/chinese \
    # 下载仿宋（simfang.ttf）
    && wget -O /usr/share/fonts/chinese/simfang.ttf https://commons-1318150703.cos.ap-nanjing.myqcloud.com/fronts/simfang.ttf \
    # 下载楷体（simkai.ttf）
    && wget -O /usr/share/fonts/chinese/simkai.ttf https://commons-1318150703.cos.ap-nanjing.myqcloud.com/fronts/simkai.ttf \
    # 下载黑体（simhei.ttf）
    && wget -O /usr/share/fonts/chinese/simhei.ttf https://commons-1318150703.cos.ap-nanjing.myqcloud.com/fronts/simhei.ttf \
    # 下载宋体 （simsun.ttc）
    && wget -O /usr/share/fonts/chinese/simsun.ttc https://commons-1318150703.cos.ap-nanjing.myqcloud.com/fronts/simsun.ttc \
    # 设置字体权限（必需，否则无法读取）
    && chmod 644 /usr/share/fonts/chinese/* \
    # 刷新字体缓存，使系统识别
    && fc-cache -fv


# 创建日志文件
RUN mkdir -m 777 -p /milk-tea-log

# 创建一个新的工作组; 创建一个新的用户，并将其加入到指定的工作组中，指定用户 ID 是 1000
RUN apk add --no-cache bash && addgroup -S deployer && adduser -S admin -G deployer -u 1000

# 为应用创建工作目录，并设置权限
RUN mkdir -p /home/eggtart-go/js && chown -R admin:deployer /home/eggtart-go

#USER admin

#ARG IMAGE_TAG
#ENV IMAGE_TAG=$IMAGE_TAG
#ENV SERVER_VERSION=$IMAGE_TAG
#ENV GOROOT=/home/eggtart-go/go
#
#ARG APP_NAME
#ENV APP_NAME=${APP_NAME}
#
#COPY --from=build /usr/local/go/lib/time/zoneinfo.zip /home/eggtart-go/go/lib/time/zoneinfo.zip
#COPY --from=build /go/release/eggtart-go /home/eggtart-go
#COPY --from=build /go/release/configs /configs
#
## --- 新增 ---
## 从构建阶段复制 JS 脚本到最终镜像中 admin 用户的主目录下
#COPY --from=build /go/release/js/ /home/eggtart-go/js/
#
#
#ENTRYPOINT ["/home/eggtart-go/eggtart-go"]
