# product.api Dockerfile
FROM golang:1.25-alpine AS builder

WORKDIR /build

RUN apk add --no-cache git make

COPY zero-demo/go.mod zero-demo/go.sum ./
RUN go mod download

# 复制所有代码（因为 product.api 依赖 product.rpc 的 client）
COPY zero-demo/product/rpc/userrpc/ ./product/rpc/userrpc/
COPY zero-demo/product/rpc/productrpc/ ./product/rpc/productrpc/
COPY zero-demo/product/rpc/product_rpc_client/ ./product/rpc/product_rpc_client/
COPY zero-demo/product/api/ ./product/api/

RUN cd product/api && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o product .

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata curl

WORKDIR /app

COPY --from=builder /build/product/api/product .
COPY --from=builder /build/product/api/etc ./etc

ENV TZ=Asia/Shanghai

EXPOSE 8080

# 健康检查端点
HEALTHCHECK --interval=30s --timeout=10s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

CMD ["./product", "-f", "etc/product-api.yaml"]