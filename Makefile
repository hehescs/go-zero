# Makefile for go-zero 微服务部署
# 简化 Docker Compose 操作

.PHONY: help build up down logs clean restart test mysql-init

# 默认目标
help:
	@echo "可用的命令:"
	@echo "  make build        - 构建所有服务镜像"
	@echo "  make up           - 启动所有服务"
	@echo "  make down         - 停止所有服务"
	@echo "  make logs         - 查看服务日志"
	@echo "  make restart      - 重启所有服务"
	@echo "  make clean        - 清理容器和镜像"
	@echo "  make test         - 测试 API 接口"
	@echo "  make mysql-init   - 手动初始化数据库"
	@echo "  make status       - 查看服务状态"

# 构建所有镜像
build:
	@echo "🔧 构建服务镜像..."
	docker-compose build

# 启动所有服务
up:
	@echo "🚀 启动所有服务..."
	docker-compose up -d
	@echo "✅ 服务已启动"
	@make status

# 停止所有服务
down:
	@echo "🛑 停止所有服务..."
	docker-compose down

# 查看日志
logs:
	@echo "📋 查看服务日志（最近50行）..."
	docker-compose logs --tail=50

# 查看特定服务日志
logs-user:
	docker-compose logs -f user-rpc

logs-product-rpc:
	docker-compose logs -f product-rpc

logs-product-api:
	docker-compose logs -f product-api

logs-mysql:
	docker-compose logs -f mysql

logs-etcd:
	docker-compose logs -f etcd

# 重启所有服务
restart:
	@echo "🔄 重启所有服务..."
	docker-compose restart
	@make status

# 查看服务状态
status:
	@echo "📊 服务状态:"
	docker-compose ps

# 清理（包括镜像和数据）
clean:
	@echo "🧹 清理容器、镜像和数据..."
	docker-compose down -v --rmi all
	@echo "⚠️  注意：MySQL 和 Etcd 数据已删除"

# 仅清理容器和镜像（保留数据）
clean-containers:
	@echo "🧹 清理容器和镜像..."
	docker-compose down --rmi all

# 测试 API
test:
	@echo "🧪 测试 API 接口..."
	@echo "\n=== 1. 创建商品 ==="
	curl -X POST http://localhost:8080/api/product/create \
		-H "Content-Type: application/json" \
		-d '{"name":"Galaxy S24","price":899.99,"stock":80}' || echo "❌ 创建失败"

	@echo "\n=== 2. 查询商品（用户ID=1，普通会员） ==="
	curl -s -X POST http://localhost:8080/api/product/info \
		-H "Content-Type: application/json" \
		-d '{"productId":1,"userId":1}'

	@echo "\n=== 3. 查询商品（用户ID=3，金牌会员，应有10%折扣） ==="
	curl -s -X POST http://localhost:8080/api/product/info \
		-H "Content-Type: application/json" \
		-d '{"productId":2,"userId":3}'

	@echo "\n=== 4. 查询商品（用户ID=2，银牌会员，应有5%折扣） ==="
	curl -s -X POST http://localhost:8080/api/product/info \
		-H "Content-Type: application/json" \
		-d '{"productId":3,"userId":2}'

	@echo "\n✅ 测试完成"

# 手动初始化数据库
mysql-init:
	@echo "📊 初始化数据库..."
	docker-compose exec mysql mysql -uroot -p123456 < /docker-entrypoint-initdb.d/01-init-databases.sql

# 进入 MySQL 命令行
mysql-cli:
	docker-compose exec mysql mysql -uroot -p123456

# 进入 Etcd 命令行
etcd-cli:
	docker-compose exec etcd etcdctl

# 查看服务发现
etcd-services:
	@echo "🔍 查看已注册的服务..."
	docker-compose exec etcd etcdctl get "" --prefix

# 开发模式（本地运行，不使用 Docker）
dev-user-rpc:
	cd zero-demo/user/rpc && go run userrpc.go -f etc/userrpc.yaml

dev-product-rpc:
	cd zero-demo/product/rpc && go run productrpc.go -f etc/productrpc.yaml

dev-product-api:
	cd zero-demo/product/api && go run product.go -f etc/product-api.yaml

# 监控资源使用
monitor:
	@echo "📈 监控资源使用..."
	docker stats zero-demo-mysql zero-demo-etcd zero-demo-user-rpc zero-demo-product-rpc zero-demo-product-api