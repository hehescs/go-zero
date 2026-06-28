#!/bin/bash

# Etcd 多实例负载均衡演示脚本

echo "========================================="
echo "Etcd 多实例负载均衡演示"
echo "========================================="
echo ""

# 创建多个 RPC 配置文件
echo "创建 RPC 实例 2 配置文件（端口 8082）..."
cd D:/workspace/demo-project/go-zero/zero-demo/user/rpc/etc
cat userrpc.yaml | sed 's/ListenOn: 0.0.0.0:8081/ListenOn: 0.0.0.0:8082/' > userrpc-8082.yaml

echo "创建 RPC 实例 3 配置文件（端口 8083）..."
cat userrpc.yaml | sed 's/ListenOn: 0.0.0.0:8081/ListenOn: 0.0.0.0:8083/' > userrpc-8083.yaml

echo ""
echo "========================================="
echo "启动多个 RPC 实例"
echo "========================================="
echo ""

# 启动 RPC 实例 1
echo "启动 RPC 实例 1 (端口 8081)..."
cd D:/workspace/demo-project/go-zero/zero-demo/user/rpc
go run userrpc.go -f etc/userrpc.yaml > /tmp/rpc_8081.log 2>&1 &
RPC1_PID=$!
echo "RPC 实例 1 PID: $RPC1_PID"

sleep 3

# 启动 RPC 实例 2
echo "启动 RPC 实例 2 (端口 8082)..."
go run userrpc.go -f etc/userrpc-8082.yaml > /tmp/rpc_8082.log 2>&1 &
RPC2_PID=$!
echo "RPC 实例 2 PID: $RPC2_PID"

sleep 3

# 启动 RPC 实例 3
echo "启动 RPC 实例 3 (端口 8083)..."
go run userrpc.go -f etc/userrpc-8083.yaml > /tmp/rpc_8083.log 2>&1 &
RPC3_PID=$!
echo "RPC 实例 3 PID: $RPC3_PID"

sleep 3

echo ""
echo "========================================="
echo "查看 Etcd 服务注册情况"
echo "========================================="
echo ""

echo "使用 etcdctl 查询服务注册:"
etcdctl get user.rpc --prefix

echo ""
echo "========================================="
echo "测试负载均衡"
echo "========================================="
echo ""

echo "发送 10 个请求，观察负载分布:"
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
echo "查看 RPC 实例日志"
echo "========================================="
echo ""

echo "RPC 实例 1 (8081) 处理的请求:"
grep "用户创建成功" /tmp/rpc_8081.log | tail -5

echo ""
echo "RPC 实例 2 (8082) 处理的请求:"
grep "用户创建成功" /tmp/rpc_8082.log | tail -5

echo ""
echo "RPC 实例 3 (8083) 处理的请求:"
grep "用户创建成功" /tmp/rpc_8083.log | tail -5

echo ""
echo "========================================="
echo "演示服务宕机自动剔除"
echo "========================================="
echo ""

echo "手动停止 RPC 实例 2..."
kill $RPC2_PID
sleep 5

echo ""
echo "再次查看 Etcd 服务注册（应该只有 2 个实例）:"
etcdctl get user.rpc --prefix

echo ""
echo "继续发送请求（应该只分发到实例 1 和 3）:"
for i in {11..15}; do
    echo "请求 $i:"
    curl -s -X POST http://localhost:8888/api/user/register \
      -H "Content-Type: application/json" \
      -d "{\"username\":\"failover_test_$i\",\"password\":\"pass$i\",\"email\":\"failover$i@test.com\"}"
    echo ""
    sleep 1
done

echo ""
echo "========================================="
echo "总结"
echo "========================================="
echo ""

echo "✅ Etcd 自动服务注册和发现"
echo "✅ 多实例自动负载均衡"
echo "✅ 宕机实例自动剔除"
echo "✅ 无需修改代码，配置简单"

echo ""
echo "按 Ctrl+C 停止所有服务..."

trap "echo ''; echo '停止所有服务...'; kill $RPC1_PID $RPC2_PID $RPC3_PID; exit" INT
wait