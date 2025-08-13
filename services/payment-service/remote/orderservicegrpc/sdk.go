package orderservice

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"sort"

	// 实际使用时需要执行以下命令添加gRPC依赖
	// go get google.golang.org/grpc
	// go get google.golang.org/grpc/credentials/insecure
	// "google.golang.org/grpc"
	// "google.golang.org/grpc/credentials/insecure"
	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/logger"
	"go.uber.org/zap"
)

// PaymentCallbackRequest 支付回调请求结构体
type PaymentCallbackRequest struct {
	OrderID       int64   `json:"order_id" binding:"required"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
	TransactionID string  `json:"transaction_id" binding:"required"`
	Success       bool    `json:"success" binding:"required"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	Timestamp     int64   `json:"timestamp" binding:"required"`
	Signature     string  `json:"signature" binding:"required"`
}

// OrderServiceClient 订单服务客户端接口
// 注意：实际项目中应从生成的pb文件导入此接口
type OrderServiceClient interface {
	// PaymentCallback 调用订单服务的支付回调接口
	PaymentCallback(ctx context.Context, in *PaymentCallbackRequest, opts ...interface{}) (map[string]interface{}, error)
}

// gRPC客户端配置
var (
	OrderServiceAddr string
)

// InitOrderServiceClient 初始化订单服务客户端配置
func InitOrderServiceClient(addr string) {
	OrderServiceAddr = addr
}

// orderServiceClient 订单服务gRPC客户端实现
// 注意：实际项目中这部分应该由protoc自动生成
type orderServiceClient struct {
	// cc *grpc.ClientConn // 实际使用时需要取消注释
}

// NewOrderServiceClient 创建订单服务gRPC客户端
func NewOrderServiceClient() (OrderServiceClient, error) {
	// 建立gRPC连接
	// 实际使用时需要取消注释以下代码
	// conn, err := grpc.Dial(OrderServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	// if err != nil {
	// 	logger.NewLogger("error", "stdout").Error("Failed to connect to order service", zap.Error(err))
	// 	return nil, err
	// }

	// 返回客户端实例
	// 实际使用时需要替换为真实实现
	return &orderServiceClient{}, nil
}

// PaymentCallback 实现OrderServiceClient接口的PaymentCallback方法
// 注意：实际项目中这部分应该由protoc自动生成
func (c *orderServiceClient) PaymentCallback(ctx context.Context, in *PaymentCallbackRequest, opts ...interface{}) (map[string]interface{}, error) {
	// 实际使用时需要实现真实的gRPC调用
	// 此处为临时实现，返回模拟数据
	logger.NewLogger("info", "stdout").WithContext(ctx).Info("Payment callback called via gRPC",
		zap.Int64("order_id", in.OrderID),
		zap.String("payment_method", in.PaymentMethod))

	// 模拟gRPC响应
	return map[string]interface{}{
		"code":    200,
		"message": "success",
		"data":    map[string]interface{}{"status": "success"},
	}, nil
}

// OrderCallback 支付回调方法
func OrderCallback(ctx context.Context, params PaymentCallbackRequest) (map[string]interface{}, error) {
	// 创建客户端
	client, err := NewOrderServiceClient()
	if err != nil {
		return nil, err
	}

	// 生成签名
	paramsMap := make(map[string]string)
	paramsMap["order_id"] = fmt.Sprintf("%d", params.OrderID)
	paramsMap["payment_method"] = params.PaymentMethod
	paramsMap["transaction_id"] = params.TransactionID
	paramsMap["success"] = fmt.Sprintf("%v", params.Success)
	paramsMap["amount"] = fmt.Sprintf("%f", params.Amount)
	paramsMap["timestamp"] = fmt.Sprintf("%d", params.Timestamp)
	params.Signature = Signature(paramsMap)

	// 调用gRPC接口
	resp, err := client.PaymentCallback(ctx, &params)
	if err != nil {
		logger.NewLogger("error", "stdout").WithContext(ctx).Error("Failed to call order service callback", zap.Error(err))
		return nil, err
	}

	return resp, nil
}

func Signature(params map[string]string) string {
	// 排序
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	// 拼接
	var str string
	for _, k := range keys {
		if k == "signature" {
			continue
		}
		str += k + "=" + params[k] + "&"
	}
	// 去掉最后一个&
	str = str[:len(str)-1]
	// 拼接密钥
	str += "&key=" + "123456"
	// md5
	hash := md5.Sum([]byte(str))
	return hex.EncodeToString(hash[:])
}
