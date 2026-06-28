# product.rpc Dockerfile
FROM golang:1.25-alpine AS builder

WORKDIR /build

RUN apk add --no-cache git protoc make

COPY zero-demo/go.mod zero-demo/go.sum ./
RUN go mod download

# 复制所有 RPC 服务代码（因为 product.rpc 依赖 user.rpc 的 proto）
COPY zero-demo/user/rpc/userrpc/ ./user/rpc/userrpc/
COPY zero-demo/product/rpc/ ./product/rpc/

RUN cd product/rpc && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o productrpc .

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata grpc_health_probe

WORKDIR /app

COPY --from=builder /build/product/rpc/productrpc .
COPY --from=builder /build/product/rpc/etc ./etc

ENV TZ=Asia/Shanghai

EXPOSE 9081

CMD ["./productrpc", "-f", "etc/productrpc.yaml"]