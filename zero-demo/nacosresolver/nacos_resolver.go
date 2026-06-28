package nacosresolver

import (
	"fmt"
	"strings"

	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/model"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"google.golang.org/grpc/resolver"
)

const nacosScheme = "nacos"

// NacosResolverBuilder 实现 gRPC resolver builder 接口
type NacosResolverBuilder struct {
	client naming_client.INamingClient
}

// NewNacosResolverBuilder 创建 Nacos resolver builder
func NewNacosResolverBuilder(client naming_client.INamingClient) *NacosResolverBuilder {
	return &NacosResolverBuilder{
		client: client,
	}
}

// Build 构建 resolver
func (b *NacosResolverBuilder) Build(target resolver.Target, cc resolver.ClientConn, opts resolver.BuildOptions) (resolver.Resolver, error) {
	// 解析 Target URL，提取服务名和参数
	// Target 格式: nacos://user.rpc?namespace=public&group=DEFAULT_GROUP
	// 或者: nacos:///user.rpc?namespace=public&group=DEFAULT_GROUP

	// 从 Target 中提取服务名
	serviceName := target.Endpoint()
	if serviceName == "" {
		// 尝试从 URL Path 中提取
		serviceName = strings.TrimPrefix(target.URL.Path, "/")
	}

	if serviceName == "" {
		return nil, fmt.Errorf("service name is required in target: %s", target.String())
	}

	// 从 URL 参数中提取 namespace 和 group
	params := parseQueryParams(target.URL.RawQuery)
	group := params["group"]
	if group == "" {
		group = "DEFAULT_GROUP"
	}

	r := &nacosResolver{
		client:      b.client,
		cc:          cc,
		serviceName: serviceName,
		group:       group,
	}

	// 启动监听服务变更
	go r.start()

	return r, nil
}

// Scheme 返回 scheme 名称
func (b *NacosResolverBuilder) Scheme() string {
	return nacosScheme
}

// nacosResolver 实现 gRPC resolver 接口
type nacosResolver struct {
	client      naming_client.INamingClient
	cc          resolver.ClientConn
	serviceName string
	group       string
}

// start 开始监听服务变更
func (r *nacosResolver) start() {
	// 初始查询服务实例
	r.resolve()

	// 监听服务变更（订阅）
	subscribeParam := vo.SubscribeParam{
		ServiceName: r.serviceName,
		GroupName:   r.group,
		SubscribeCallback: func(services []model.Instance, err error) {
			if err != nil {
				return
			}
			r.updateAddresses(services)
		},
	}

	_ = r.client.Subscribe(&subscribeParam)
}

// resolve 查询并更新服务地址
func (r *nacosResolver) resolve() {
	instances, err := r.client.SelectInstances(vo.SelectInstancesParam{
		ServiceName: r.serviceName,
		GroupName:   r.group,
		HealthyOnly: true,
	})

	if err != nil {
		return
	}

	r.updateAddresses(instances)
}

// updateAddresses 更新服务地址列表
func (r *nacosResolver) updateAddresses(instances []model.Instance) {
	var addresses []resolver.Address
	for _, instance := range instances {
		addresses = append(addresses, resolver.Address{
			Addr: fmt.Sprintf("%s:%d", instance.Ip, instance.Port),
		})
	}

	r.cc.UpdateState(resolver.State{
		Addresses: addresses,
	})
}

// ResolveNow 立即解析
func (r *nacosResolver) ResolveNow(resolver.ResolveNowOptions) {
	r.resolve()
}

// Close 关闭 resolver
func (r *nacosResolver) Close() {
	// 取消订阅
	_ = r.client.Unsubscribe(&vo.SubscribeParam{
		ServiceName: r.serviceName,
		GroupName:   r.group,
	})
}

// parseQueryParams 解析 URL 参数
func parseQueryParams(query string) map[string]string {
	params := make(map[string]string)
	if query == "" {
		return params
	}

	pairs := strings.Split(query, "&")
	for _, pair := range pairs {
		kv := strings.Split(pair, "=")
		if len(kv) == 2 {
			params[kv[0]] = kv[1]
		}
	}

	return params
}

// Register 注册 Nacos resolver
func Register(client naming_client.INamingClient) {
	resolver.Register(NewNacosResolverBuilder(client))
}