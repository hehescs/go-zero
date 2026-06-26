#!/bin/bash

# Nacos 服务发现完整演示脚本

echo "========================================="
echo "步骤 1: 验证 Nacos 是否运行"
echo "========================================="
echo ""

# 检查 Nacos 容器是否运行
echo "检查 Docker 中的 Nacos 容器:"
docker ps | grep nacos || echo "⚠️ 没有发现运行中的 Nacos 容器"

echo ""
echo "尝试访问 Nacos API:"
curl -s -X GET "http://localhost:8848/nacos/v1/ns/service/list?pageNo=1&pageSize=10" || echo "⚠️ 无法访问 Nacos API"

echo ""
echo "========================================="
echo "步骤 2: 启动 RPC 服务实例"
echo "========================================="
echo ""

# 停止所有可能运行的旧服务
echo "停止旧服务..."
powershell -Command "Get-Process | Where-Object {$_.ProcessName -eq 'userrpc' -or $_.ProcessName -eq 'user'} | Stop-Process -Force"
sleep 2

# 启动 RPC 实例 1 (端口 8081)
echo "启动 RPC 实例 1 (端口 8081)..."
cd D:/workspace/demo-project/go-zero/zero-demo/user/rpc
go run userrpc.go -f etc/userrpc.yaml > /tmp/rpc_8081.log 2>&1 &
RPC1_PID=$!
echo "RPC 实例 1 PID: $RPC1_PID"

sleep 3

echo ""
echo "查看 RPC 实例 1 启动日志:"
cat /tmp/rpc_8081.log

echo ""
echo "========================================="
echo "步骤 3: 查看 Nacos 服务注册情况"
echo "========================================="
echo ""

echo "查询 Nacos 注册的服务列表:"
curl -s -X GET "http://localhost:8848/nacos/v1/ns/instance/list?serviceName=user.rpc" | jq . || echo "⚠️ 无法查询服务列表"

echo ""
echo "如果看不到 user.rpc，请手动访问 Nacos 控制台:"
echo "http://localhost:8848/nacos"
echo "用户名/密码: nacos/nacos"
echo "进入【服务管理】→【服务列表】查看"

echo ""
echo "========================================="
echo "步骤 4: 启动 API 服务"
echo "========================================="
echo ""

cd D:/workspace/demo-project/go-zero/zero-demo/user/api
echo "启动 API 服务..."
go run user.go -f etc/user-api.yaml > /tmp/api.log 2>&1 &
API_PID=$!
echo "API 服务 PID: $API_PID"

sleep 3

echo ""
echo "查看 API 服务启动日志:"
cat /tmp/api.log

echo ""
echo "========================================="
echo "步骤 5: 测试接口"
echo "========================================="
echo ""

echo "测试注册接口:"
curl -X POST http://localhost:8888/api/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test_user","password":"123456","email":"test@test.com"}'

echo ""
echo ""
echo "========================================="
echo "步骤 6: 多实例负载均衡演示"
echo "========================================="
echo ""

echo "创建 RPC 实例 2 配置文件 (端口 8082)..."
cd D:/workspace/demo-project/go-zero/zero-demo/user/rpc
cat etc/userrpc.yaml | sed 's/ListenOn: 0.0.0.0:8081/ListenOn: 0.0.0.0:8082/' > etc/userrpc-8082.yaml

echo "启动 RPC 实例 2 (端口 8082)..."
go run userrpc.go -f etc/userrpc-8082.yaml > /tmp/rpc_8082.log 2>&1 &
RPC2_PID=$!
echo "RPC 实例 2 PID: $RPC2_PID"

sleep 3

echo ""
echo "查看 Nacos 服务列表 (应该有 2 个实例):"
curl -s -X GET "http://localhost:8848/nacos/v1/ns/instance/list?serviceName=user.rpc" | jq .

echo ""
echo "========================================="
echo "步骤 7: 测试负载均衡"
echo "========================================="
echo ""

echo "发送 10 个请求，观察负载均衡:"
for i in {1..10}; do
    echo "请求 $i:"
    curl -s -X POST http://localhost:8888/api/user/register \
      -H "Content-Type: application/json" \
      -d "{\"username\":\"load_test_$i\",\"password\":\"pass$i\",\"email\":\"load$i@test.com\"}"
    echo ""
    sleep 1
done

echo ""
echo "========================================="
echo "步骤 8: 查看服务处理日志"
echo "========================================="
echo ""

echo "RPC 实例 1 (8081) 日志:"
tail -20 /tmp/rpc_8081.log | grep "用户创建"

echo ""
echo "RPC 实例 2 (8082) 日志:"
tail -20 /tmp/rpc_8082.log | grep "用户创建"

echo ""
echo "========================================="
echo "总结"
echo "========================================="
echo ""
echo "✅ Nacos 服务发现功能演示完成"
echo ""
echo "关键价值:"
echo "1. 动态服务发现: API 无需硬编码 RPC 地址"
echo "2. 多实例负载均衡: Nacos 自动分发请求"
echo "3. 服务健康检查: 宕机实例自动剔除"
echo ""
echo "访问 Nacos 控制台查看详细信息:"
echo "http://localhost:8848/nacos"
echo ""
echo "按 Ctrl+C 停止所有服务..."

# 等待用户中断
trap "echo ''; echo '停止所有服务...'; kill $RPC1_PID $RPC2_PID $API_PID; exit" INT
wait