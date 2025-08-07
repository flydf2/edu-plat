package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/logger"
	"go.uber.org/zap"
)

// PaymentClient 支付服务客户端
 type PaymentClient struct {
	baseURL    string
	httpClient *http.Client
	logger     logger.Logger
}

// NewPaymentClient 创建支付服务客户端实例
func NewPaymentClient(cfg *config.Config, logger logger.Logger) *PaymentClient {
	return &PaymentClient{
		baseURL: cfg.Payment.ServiceURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger,
	}
}

// InitiateRefundRequest 退款请求参数
 type InitiateRefundRequest struct {
	PaymentID    int64   `json:"payment_id"`
	RefundAmount float64 `json:"refund_amount"`
	Reason       string  `json:"reason"`
}

// InitiateRefundResponse 退款响应
 type InitiateRefundResponse struct {
	Success   bool    `json:"success"`
	Message   string  `json:"message"`
	RefundID  string  `json:"refund_id"`
	Errorcode string  `json:"error_code"`
}

// GetPaymentIDByOrderID 通过订单ID查询支付ID
func (c *PaymentClient) GetPaymentIDByOrderID(ctx context.Context, orderID int64) (int64, error) {
	// 构建请求URL
	url := fmt.Sprintf("%s/payments/order/%d", c.baseURL, orderID)

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		c.logger.Error("Failed to create get payment ID request", zap.Error(err))
		return 0, err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("Failed to send get payment ID request", zap.Error(err))
		return 0, err
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Error("Failed to read get payment ID response", zap.Error(err))
		return 0, err
	}

	// 解析响应
	var result struct {
		Success   bool  `json:"success"`
		Message   string  `json:"message"`
		PaymentID int64 `json:"payment_id"`
		Errorcode string  `json:"error_code"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		c.logger.Error("Failed to unmarshal get payment ID response", zap.Error(err), zap.String("response_body", string(body)))
		return 0, err
	}

	// 检查响应状态
	if !result.Success {
		errMsg := fmt.Sprintf("Get payment ID failed: %s", result.Message)
		c.logger.Error(errMsg, zap.Int64("order_id", orderID))
		return 0, errors.New(errMsg)
	}

	c.logger.Info("Get payment ID successfully", zap.Int64("order_id", orderID), zap.Int64("payment_id", result.PaymentID))
	return result.PaymentID, nil
}

// InitiateRefund 调用支付服务发起退款
func (c *PaymentClient) InitiateRefund(ctx context.Context, paymentID int64, refundAmount float64, reason string) error {
	// 构建请求URL
	url := fmt.Sprintf("%s/payments/%d/refund", c.baseURL, paymentID)

	// 创建请求体
	requestBody := InitiateRefundRequest{
		PaymentID:    paymentID,
		RefundAmount: refundAmount,
		Reason:       reason,
	}

	// 序列化为JSON
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		c.logger.Error("Failed to marshal refund request", zap.Error(err))
		return err
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		c.logger.Error("Failed to create refund request", zap.Error(err))
		return err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("Failed to send refund request", zap.Error(err))
		return err
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Error("Failed to read refund response", zap.Error(err))
		return err
	}

	// 解析响应
	var refundResponse InitiateRefundResponse
	if err := json.Unmarshal(body, &refundResponse); err != nil {
		c.logger.Error("Failed to unmarshal refund response", zap.Error(err), zap.String("response_body", string(body)))
		return err
	}

	// 检查响应状态
	if !refundResponse.Success {
		errMsg := fmt.Sprintf("Refund failed: %s", refundResponse.Message)
		c.logger.Error(errMsg, zap.Int64("payment_id", paymentID))
		return errors.New(errMsg)
	}

	c.logger.Info("Refund initiated successfully", zap.Int64("payment_id", paymentID), zap.String("refund_id", refundResponse.RefundID))
	return nil
}