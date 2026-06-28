package nacosregister

import (
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

// NacosRegistrar Nacos 服务注册器
type NacosRegistrar struct {
	client      naming_client.INamingClient
	serviceName string
	ip          string
	port        uint64
	group       string
	namespace   string
}

// NewNacosRegistrar 创建 Nacos 服务注册器
func NewNacosRegistrar(host string, port uint64, username, password, namespace string) (*NacosRegistrar, error) {
	// 创建 Nacos 客户端
	client, err := clients.NewNamingClient(
		vo.NacosClientParam{
			ClientConfig: &constant.ClientConfig{
				NamespaceId:         namespace,
				TimeoutMs:           5000,
				NotLoadCacheAtStart: true,
				LogLevel:            "info",
				Username:            username,
				Password:            password,
			},
			ServerConfigs: []constant.ServerConfig{
				{
					IpAddr: host,
					Port:   port,
				},
			},
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create Nacos client: %v", err)
	}

	return &NacosRegistrar{
		client:    client,
		namespace: namespace,
	}, nil
}

// Register 注册服务到 Nacos
func (r *NacosRegistrar) Register(serviceName, listenOn, group string) error {
	// 解析监听地址，提取 IP 和端口
	ip, port, err := parseListenOn(listenOn)
	if err != nil {
		return err
	}

	r.serviceName = serviceName
	r.ip = ip
	r.port = port
	r.group = group

	// 注册服务实例
	success, err := r.client.RegisterInstance(vo.RegisterInstanceParam{
		Ip:          ip,
		Port:        port,
		ServiceName: serviceName,
		GroupName:   group,
		Weight:      10,
		Enable:      true,
		Healthy:     true,
		Ephemeral:   true, // 临时实例，服务停止后自动删除
		Metadata: map[string]string{
			"preserved.register.source": "go-zero",
		},
	})

	if err != nil {
		return fmt.Errorf("failed to register to Nacos: %v", err)
	}

	if !success {
		return fmt.Errorf("failed to register to Nacos: registration returned false")
	}

	log.Printf("✅ RPC service registered to Nacos: %s -> %s:%d (group: %s)", serviceName, ip, port, group)
	return nil
}

// Deregister 从 Nacos 取消注册
func (r *NacosRegistrar) Deregister() error {
	if r.client == nil || r.serviceName == "" {
		return nil
	}

	success, err := r.client.DeregisterInstance(vo.DeregisterInstanceParam{
		Ip:          r.ip,
		Port:        r.port,
		ServiceName: r.serviceName,
		GroupName:   r.group,
		Ephemeral:   true,
	})

	if err != nil {
		log.Printf("⚠️ Failed to deregister from Nacos: %v", err)
		return err
	}

	if success {
		log.Printf("✅ RPC service deregistered from Nacos: %s", r.serviceName)
	}

	return nil
}

// parseListenOn 解析监听地址（格式: "0.0.0.0:8081" 或 "localhost:8081"）
func parseListenOn(listenOn string) (string, uint64, error) {
	parts := strings.Split(listenOn, ":")
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid listenOn format: %s", listenOn)
	}

	host := parts[0]
	portStr := parts[1]

	port, err := strconv.ParseUint(portStr, 10, 64)
	if err != nil {
		return "", 0, fmt.Errorf("invalid port: %s", portStr)
	}

	// 如果 host 是 0.0.0.0 或空，对于本地测试使用 127.0.0.1
	if host == "0.0.0.0" || host == "" || host == "localhost" {
		return "127.0.0.1", port, nil
	}

	return host, port, nil
}

// getLocalIP 获取本机可用的 IP 地址
func getLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	// 优先选择局域网 IP（192.168.x.x, 10.x.x.x）
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				ip := ipnet.IP.String()
				// 优先返回局域网 IP
				if strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "172.") {
					return ip, nil
				}
			}
		}
	}

	// 如果没有局域网 IP，返回 localhost（适合单机测试）
	return "127.0.0.1", nil
}