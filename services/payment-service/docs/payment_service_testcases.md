# 支付服务测试用例文档

## 概述
本文档记录了支付服务所有接口的测试用例，确保服务的功能正确性和稳定性。

## 测试文件
- `test/unit/payment_service_test.go`: 原有的测试文件，包含部分基础测试
- `test/unit/payment_service_all_test.go`: 新增的测试文件，包含所有接口的测试用例

## 测试覆盖的接口
以下是测试覆盖的所有`PaymentService`接口方法：

1. `CreatePayment(ctx context.Context, orderID, userID int64, amount float64, channel model.PaymentChannel) (*model.Payment, error)`
2. `GetPayment(ctx context.Context, paymentID int64) (*model.Payment, error)`
3. `GetPaymentsByOrderID(ctx context.Context, orderID int64) ([]*model.Payment, error)`
4. `GetPaymentsByUserID(ctx context.Context, userID int64) ([]*model.Payment, error)`
5. `HandlePaymentResult(ctx context.Context, paymentID int64, transactionID, channelTradeNo string, success bool, paymentTime time.Time) error`
6. `InitiateRefund(ctx context.Context, paymentID int64, refundAmount float64, reason string) error`
7. `HandleRefundResult(ctx context.Context, paymentID int64, success bool, refundAmount float64) error`
8. `GetPaymentStatus(ctx context.Context, paymentID int64) (model.PaymentStatus, error)`
9. `ConfirmOfflinePayment(ctx context.Context, orderID, userID int64) (*model.Payment, error)`
10. `ConfirmOfflinePaymentByPaymentID(ctx context.Context, paymentID, userID int64) (*model.Payment, error)`

## 测试用例详情

### 1. CreatePayment 测试
- 正常创建支付记录
- 无效参数测试（orderID<=0, userID<=0, amount<=0）

### 2. GetPayment 测试
- 获取存在的支付记录
- 获取不存在的支付记录

### 3. GetPaymentsByOrderID 测试
- 获取指定订单的所有支付记录
- 验证返回的支付记录数量和内容

### 4. GetPaymentsByUserID 测试
- 获取指定用户的所有支付记录
- 验证返回的支付记录数量和内容

### 5. HandlePaymentResult 测试
- 处理支付成功的情况
- 处理支付失败的情况
- 处理不存在的支付记录

### 6. InitiateRefund 测试
- 正常发起退款
- 支付状态不允许退款的情况
- 无效退款金额的情况（<=0, >支付金额, 超过剩余可退金额）

### 7. HandleRefundResult 测试
- 处理部分退款成功的情况
- 处理全额退款成功的情况
- 处理退款失败的情况

### 8. GetPaymentStatus 测试
- 获取存在的支付记录状态
- 获取不存在的支付记录状态

### 9. ConfirmOfflinePayment 测试
- 正常确认线下支付
- 验证支付状态更新和交易ID生成

### 10. ConfirmOfflinePaymentByPaymentID 测试
- 正常通过支付ID确认线下支付
- 验证支付状态更新和交易ID生成

## 测试执行方式
在项目根目录下执行以下命令运行测试：

```bash
# 运行所有测试
go test ./test/unit/... -v

# 运行特定测试文件
go test ./test/unit/payment_service_all_test.go -v
```

## 测试覆盖率
通过以下命令查看测试覆盖率：

```bash
# 生成覆盖率报告
go test ./test/unit/... -coverprofile=coverage.out

# 查看覆盖率报告
go tool cover -html=coverage.out
```

## 修改记录
- 2023-11-23: 创建测试文档，记录所有支付服务接口的测试用例