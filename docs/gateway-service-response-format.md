# 网关服务响应格式统一修改

## 修改目的
统一网关服务的接口返回格式，使其符合标准结构 `{code: number, message: string, data: object}`。

## 修改内容
1. **正常响应(200-299)**：
   - 添加了响应修改器(`ModifyResponse`)，将所有正常响应统一格式化为标准结构
   - 保留原始响应状态码
   - 将原始响应内容放入`data`字段

2. **502错误响应**：
   - 修改前：包含`code`、`message`和`timestamp`字段
   - 修改后：包含`code`、`message`和`data`字段，移除`timestamp`

3. **404错误响应**：
   - 修改前：包含`code`、`message`和`timestamp`字段
   - 修改后：包含`code`、`message`和`data`字段，移除`timestamp`

4. **503错误响应**：
   - 修改前：包含`code`、`message`和`timestamp`字段
   - 修改后：包含`code`、`message`和`data`字段，移除`timestamp`

## 修改后格式示例
```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

## 实现细节
- 添加了`encoding/json`包导入以支持JSON处理
- 使用`ModifyResponse`函数拦截所有响应并统一格式
- 对于正常响应，尝试将原始内容解析为JSON并放入`data`字段；若解析失败，则将原始内容作为字符串放入`data`字段
- 对于错误响应，直接构造标准格式的响应

## 相关文件修改
- <mcfile name="proxy.go" path="/System/Volumes/Data/webcode/service-edt-plat/services/gateway-service/internal/proxy/proxy.go" />

## 修改时间
2023-10-17 15:30:45