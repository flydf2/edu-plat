package orderservice

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"

	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/logger"
	"go.uber.org/zap"
	// 由于无法导入 github.com/pingcap/log，使用项目中已有的日志模块
	// 原代码中已经导入了 logger 包，故移除该无效导入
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

// OrderService 订单服务接口
type OrderServiceClient interface {
	createRequest(ctx context.Context, api string, data any) (*http.Request, error)
	handleResponse(ctx context.Context, req *http.Request) (map[string]interface{}, error)

	OrderCallback(ctx context.Context, params PaymentCallbackRequest) (map[string]interface{}, error)
}

// orderService 实现OrderService接口
type orderServiceClient struct {
	OrderServiceURL string
}

var ServiceURL string

// InitOrderServiceClient 初始化订单服务客户端
func InitOrderServiceClient(pOrderServiceURL string) {
	ServiceURL = pOrderServiceURL
}

// 创建用户服务客户端
func NewOrderServiceClient() OrderServiceClient {
	return &orderServiceClient{
		OrderServiceURL: ServiceURL,
	}
}

func (c *orderServiceClient) OrderCallback(ctx context.Context, params PaymentCallbackRequest) (map[string]interface{}, error) {
	api := "/api/v1/orders/payment/callback"

	paramsMap := make(map[string]string)
	paramsMap["order_id"] = fmt.Sprintf("%d", params.OrderID)
	paramsMap["payment_method"] = params.PaymentMethod
	paramsMap["transaction_id"] = params.TransactionID
	paramsMap["success"] = fmt.Sprintf("%v", params.Success)
	paramsMap["amount"] = fmt.Sprintf("%f", params.Amount)
	paramsMap["timestamp"] = fmt.Sprintf("%d", params.Timestamp)
	params.Signature = Signature(paramsMap)

	req, err := c.createRequest(ctx, api, params)
	if err != nil {
		return nil, err
	}
	resRespone, err := c.handleResponse(ctx, req)
	if err != nil {
		return nil, err
	}
	return resRespone, nil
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
func (c *orderServiceClient) createRequest(ctx context.Context, api string, data any) (*http.Request, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Error("Failed to marshal login data", zap.Error(err))
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.OrderServiceURL+api, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error("Failed to create request", zap.Error(err))
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// 处理用户服务响应
func (c *orderServiceClient) handleResponse(ctx context.Context, req *http.Request) (map[string]interface{}, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Error("Failed to call Order service", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// 记录失败的登录尝试
		log.Error("Order service returned non-200 status code", zap.Int("statusCode", resp.StatusCode))
		return nil, fmt.Errorf("invalid credentials: Order service returned status code %d", resp.StatusCode)
	}

	// 解析响应
	var resResponse map[string]interface{}
	// 打印响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("Failed to read response body", zap.Error(err))
		return nil, err
	}
	log.Info("Order service response body", zap.String("body", string(body)))
	if err := json.Unmarshal(body, &resResponse); err != nil {
		log.Error("Failed to decode Order service response", zap.Error(err))
		return nil, err
	}

	return resResponse, nil
}
