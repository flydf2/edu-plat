# Auth Service 修改记录

## 修改概述
本文档记录了对认证服务(auth-service)的主要修改，旨在解决服务间依赖问题并修复编译错误。

## 修改内容

### 1. 移除对用户服务internal包的依赖
- 修改文件: `internal/service/auth_service.go`
  - 移除了对`user-service/internal/service`包的导入
  - 从`authService`结构体中移除`userService`字段
  - 更新`NewAuthService`函数，不再接收`userService`参数

- 修改文件: `internal/service/auth_service_impl.go`
  - 重写`Login`方法，将直接调用用户服务internal包的逻辑替换为通过HTTP API调用
  - 添加必要的HTTP客户端包导入

- 修改文件: `cmd/http/main.go`
  - 移除对`user-service/internal/repository`和`user-service/internal/service`包的导入
  - 移除初始化用户服务依赖的代码
  - 更新`authServiceInstance`初始化代码，不再传递`userService`参数

### 2. 修复编译错误
- 修改文件: `internal/service/auth_service_impl.go`
  - 修复`StoreCaptcha`参数类型错误，将`time.Duration`转换为`time.Time`
  - 修复`VerifyCaptcha`返回值数量不匹配的问题

- 修改文件: `cmd/http/main.go`
  - 修复错误使用包名`authService`代替变量名`authServiceInstance`的问题

## 依赖管理
- 修改文件: `go.mod`
  - 添加`user-service`依赖
  - 添加replace指令，将`user-service`依赖指向本地文件系统路径
  - 运行`go mod tidy`更新依赖

## 验证
- 成功编译代码: `go build -o auth-service cmd/http/main.go`

## 后续工作
- 测试HTTP API调用是否正常工作
- 确保认证服务与用户服务之间的通信稳定
- 监控生产环境中的性能和错误