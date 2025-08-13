# 支付服务gRPC集成改造

## 改造背景

将支付服务中对订单服务的HTTP调用转换为gRPC调用，以提高服务间通信效率和可靠性。

## 改造内容

### 1. 修改文件

`/System/Volumes/Data/webcode/service-edt-plat/services/payment-service/remote/orderservice/sdk.go`

### 2. 主要变更

1. **替换HTTP依赖为gRPC依赖**
   - 移除`net/http`、`bytes`、`io`等HTTP相关包
   - 添加gRPC相关包依赖（通过注释说明安装方法）

2. **重构客户端接口和实现**
   - 定义了新的`OrderServiceClient`接口
   - 实现了`orderServiceClient`结构体
   - 实现了接口方法`PaymentCallback`

3. **修改客户端初始化逻辑**
   - 添加了`OrderServiceAddr`变量存储gRPC服务地址
   - 实现`InitOrderServiceClient`函数设置gRPC地址
   - 实现`NewOrderServiceClient`函数创建gRPC客户端实例

4. **实现支付回调方法**
   - 重构`OrderCallback`函数使用gRPC调用
   - 保持签名生成逻辑不变

5. **移除冗余代码**
   - 删除HTTP相关实现方法
   - 删除重复定义的结构体和接口

## 解决的问题

1. **重复声明问题**
   - 移除了重复的`PaymentCallbackRequest`结构体定义
   - 移除了重复的`NewOrderServiceClient`函数定义

2. **依赖问题**
   - 添加了gRPC依赖包的安装说明

3. **接口实现问题**
   - 完成了`OrderServiceClient`接口的实现
   - 修复了函数调用参数不匹配的问题

## 后续步骤

1. **创建或使用订单服务的.proto文件**
   ```protobuf
   syntax = "proto3";

   package order;

   option go_package = ".";

   message PaymentCallbackRequest {
     int64 order_id = 1;
     string payment_method = 2;
     string transaction_id = 3;
     bool success = 4;
     double amount = 5;
     int64 timestamp = 6;
     string signature = 7;
   }

   message PaymentCallbackResponse {
     int32 code = 1;
     string message = 2;
     map<string, string> data = 3;
   }

   service OrderService {
     rpc PaymentCallback(PaymentCallbackRequest) returns (PaymentCallbackResponse);
   }
   ```

2. **安装gRPC依赖**
   ```bash
   # 在payment-service目录下执行
   go get google.golang.org/grpc
   go get google.golang.org/grpc/credentials/insecure
   ```

3. **使用protoc生成Go代码**
   ```bash
   protoc --go_out=. --go-grpc_out=. order.proto
   ```

4. **在支付服务中引入生成的pb文件**
   - 取消注释代码中的gRPC依赖导入
   - 取消注释`orderServiceClient`结构体中的`cc`字段
   - 取消注释`NewOrderServiceClient`函数中的gRPC连接代码
   - 删除手动实现的`PaymentCallback`方法，使用生成的代码

5. **确保订单服务已实现gRPC接口**

## 注意事项

1. 本改造假设订单服务已提供或将要提供gRPC接口
2. 实际使用时需要替换示例中的服务地址和端口
3. 生产环境中应使用安全的gRPC连接配置
4. 签名生成逻辑保持不变
5. 当前代码中的gRPC调用为模拟实现，实际使用时需要替换为真实调用