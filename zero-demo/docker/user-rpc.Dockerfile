# user.rpc Dockerfile
FROM golang:1.25-alpine AS builder

WORKDIR /build

# 安装编译依赖
RUN apk add --no-cache git protoc make

# 复制 go.mod 和 go.sum
COPY zero-demo/go.mod zero-demo/go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY zero-demo/user/rpc/ ./user/rpc/

# 编译
RUN cd user/rpc && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o userrpc .

# 最终镜像
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# 从 builder 复制编译产物
COPY --from=builder /build/user/rpc/userrpc .
COPY --from=builder /build/user/rpc/etc ./etc

# 时区设置
ENV TZ=Asia/Shanghai

EXPOSE 8081

CMD ["./userrpc", "-f", "etc/userrpc.yaml"]