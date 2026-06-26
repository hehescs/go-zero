#!/bin/bash

# 启动多个 RPC 实例演示 Nacos 负载均衡

echo "=== 启动 RPC 实例 1（端口 8081） ==="
cd user/rpc
go run userrpc.go -f etc/userrpc.yaml &
RPC1_PID=$!

sleep 2

echo "=== 启动 RPC 实例 2（端口 8082） ==="
# 临时修改端口
cat etc/userrpc.yaml | sed 's/ListenOn: 0.0.0.0:8081/ListenOn: 0.0.0.0:8082/' > /tmp/userrpc-8082.yaml
go run userrpc.go -f /tmp/userrpc-8082.yaml &
RPC2_PID=$!

sleep 2

echo "=== 启动 RPC 实例 3（端口 8083） ==="
# 临时修改端口
cat etc/userrpc.yaml | sed 's/ListenOn: 0.0.0.0:8081/ListenOn: 0.0.0.0:8083/' > /tmp/userrpc-8083.yaml
go run userrpc.go -f /tmp/userrpc-8083.yaml &
RPC3_PID=$!

sleep 2

echo "=== 所有 RPC 实例启动完成 ==="
echo "RPC1 PID: $RPC1_PID (端口 8081)"
echo "RPC2 PID: $RPC2_PID (端口 8082)"
echo "RPC3 PID: $RPC3_PID (端口 8083)"

echo ""
echo "=== 查看 Nacos 服务注册情况 ==="
echo "访问: http://localhost:8848/nacos"
echo "用户名/密码: nacos/nacos"
echo "进入【服务管理】→【服务列表】"
echo "应该能看到 user.rpc 有 3 个实例"

echo ""
echo "=== 启动 API 服务 ==="
cd ../..
cd user/api
go run user.go -f etc/user-api.yaml &
API_PID=$!

sleep 2

echo "=== API 服务启动完成 ==="
echo "API PID: $API_PID (端口 8888)"

echo ""
echo "=== 测试负载均衡 ==="
echo "连续注册 10 个用户，观察请求如何分发到不同 RPC 实例"

for i in {1..10}; do
    echo "请求 $i:"
    curl -X POST http://localhost:8888/api/user/register \
      -H "Content-Type: application/json" \
      -d "{\"username\":\"user_$i\",\"password\":\"pass$i\",\"email\":\"user$i@test.com\"}"
    echo ""
    sleep 1
done

echo ""
echo "=== 观察 RPC 实例日志 ==="
echo "每个 RPC 实例会打印自己处理了多少请求"
echo "Nacos 会自动负载均衡，请求均匀分布到 3 个实例"

echo ""
echo "=== 按 Ctrl+C 停止所有服务 ==="
trap "kill $RPC1_PID $RPC2_PID $RPC3_PID $API_PID; exit" INT

wait