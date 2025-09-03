package grpc

import (
	"context"
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/grpc/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ClientManager GRPC客户端管理器
type ClientManager struct {
	conf        *config.Config
	userClient  server.UserServiceClient
	connections map[string]*grpc.ClientConn
}

// NewClientManager 创建GRPC客户端管理器
func NewClientManager(conf *config.Config) (*ClientManager, error) {
	cm := &ClientManager{
		conf:        conf,
		connections: make(map[string]*grpc.ClientConn),
	}

	// 初始化user-service客户端
	if err := cm.initUserServiceClient(); err != nil {
		return nil, fmt.Errorf("failed to initialize user service client: %v", err)
	}

	return cm, nil
}

// 初始化user-service客户端
func (cm *ClientManager) initUserServiceClient() error {
	// 构建连接地址
	addr := fmt.Sprintf("%s:%d", cm.conf.GRPC.UserService.Host, cm.conf.GRPC.UserService.Port)

	// 解析超时时间
	timeout, err := time.ParseDuration(cm.conf.GRPC.UserService.Timeout)
	if err != nil {
		return fmt.Errorf("invalid timeout format: %v", err)
	}

	// 创建连接上下文
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 建立GRPC连接
	conn, err := grpc.DialContext(
		ctx,
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to user service: %v", err)
	}

	// 保存连接和客户端
	cm.connections["user_service"] = conn
	cm.userClient = server.NewUserServiceClient(conn)

	return nil
}

// GetUserServiceClient 获取user-service客户端
func (cm *ClientManager) GetUserServiceClient() server.UserServiceClient {
	return cm.userClient
}

// Close 关闭所有GRPC连接
func (cm *ClientManager) Close() error {
	for _, conn := range cm.connections {
		if err := conn.Close(); err != nil {
			return err
		}
	}
	return nil
}
