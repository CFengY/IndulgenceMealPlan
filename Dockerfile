# 目标运行平台固定为 linux/amd64（部署机为 x86_64）
# 若处于无法直连 Docker Hub 的网络，可用国内镜像源覆盖：
#   docker build --build-arg GO_IMAGE=docker.1ms.run/library/golang:1.27-alpine \
#                --build-arg RUNTIME_IMAGE=docker.1ms.run/library/alpine:3.20 \
#                -t indulgence-meal-plan:local .
ARG GO_IMAGE=golang:1.27-alpine
ARG RUNTIME_IMAGE=alpine:3.20
ARG TARGET_PLATFORM=linux/amd64

# ---------- 构建阶段 ----------
FROM --platform=$TARGET_PLATFORM ${GO_IMAGE} AS builder

# 国内网络可用 goproxy.cn，海外可覆盖为 https://proxy.golang.org,direct
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY} \
    GOTOOLCHAIN=local \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /src

# 先只拷贝依赖清单，最大化利用构建缓存
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -trimpath -ldflags="-s -w" -o /out/server .

# ---------- 运行阶段 ----------
FROM --platform=$TARGET_PLATFORM ${RUNTIME_IMAGE}

# ca-certificates: 访问 AI 接口等 HTTPS 服务
# tzdata:          DSN 使用 loc=Local，日志按本地时区输出
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 -s /sbin/nologin app

ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /out/server /app/server

# uploads 为上传目录（对外以 /images 暴露），日志默认输出到 stdout
RUN mkdir -p /app/uploads && chown -R app:app /app

USER app

EXPOSE 8080

ENTRYPOINT ["/app/server"]
