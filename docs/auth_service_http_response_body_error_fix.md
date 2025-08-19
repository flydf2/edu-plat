# 认证服务HTTP响应体读取错误修复记录

## 问题描述
在`/System/Volumes/Data/webcode/service-edt-plat/services/auth-service/remote/userservice/sdk.go`文件中的`HandleUserServiceResponse`函数出现了"http: read on closed response body"错误。

## 错误原因分析
通过查看代码，发现错误出现在以下代码段：
```go
// 解析响应
var loginResponse map[string]interface{}
// 打印响应体
body, err := io.ReadAll(resp.Body)
if err != nil {
	log.Error("Failed to read response body", zap.Error(err))
	return 0, err
}
log.Info("User service response body", zap.String("body", string(body)))
if err := json.NewDecoder(resp.Body).Decode(&loginResponse); err != nil {
	log.Error("Failed to decode user service response", zap.Error(err))
	return 0, err
}
```

错误原因：
1. 代码首先使用`io.ReadAll(resp.Body)`读取了整个响应体内容到`body`变量中
2. 这会将响应体的读取位置移到流的末尾
3. 然后代码尝试使用`json.NewDecoder(resp.Body).Decode(&loginResponse)`再次从响应体读取数据
4. 但此时响应体已经没有更多数据可读，且在`DoUserServiceRequest`函数中已通过`defer resp.Body.Close()`标记为将在函数返回后关闭
5. 因此，当尝试第二次读取时，就会出现"http: read on closed response body"错误

## 修复方案
修改代码，只读取响应体一次，并使用已读取的数据进行JSON解析：
```go
// 解析响应
var loginResponse map[string]interface{}
// 打印响应体
body, err := io.ReadAll(resp.Body)
if err != nil {
	log.Error("Failed to read response body", zap.Error(err))
	return 0, err
}
log.Info("User service response body", zap.String("body", string(body)))
if err := json.Unmarshal(body, &loginResponse); err != nil {
	log.Error("Failed to decode user service response", zap.Error(err))
	return 0, err
}
```

## 修复效果
1. 代码现在只读取响应体一次，避免了尝试读取已关闭或已耗尽的响应体流
2. 使用`json.Unmarshal`直接解析内存中的响应体数据，而不是再次从HTTP响应体读取
3. 错误"http: read on closed response body"被彻底解决
4. 代码的性能也略有提升，因为避免了重复读取相同的数据

## 代码变更对比
修复前：
```go
if err := json.NewDecoder(resp.Body).Decode(&loginResponse); err != nil {
	log.Error("Failed to decode user service response", zap.Error(err))
	return 0, err
}
```

修复后：
```go
if err := json.Unmarshal(body, &loginResponse); err != nil {
	log.Error("Failed to decode user service response", zap.Error(err))
	return 0, err
}
```

## 总结
这个错误是由于对HTTP响应体的不正确处理导致的。在处理HTTP响应时，应该注意：
1. 响应体只能被读取一次
2. 读取后应避免再次尝试读取
3. 如果需要多次使用响应体数据，应将其读取到内存中后再进行操作
4. 始终使用`defer resp.Body.Close()`确保响应体在使用后被正确关闭

这个修复不仅解决了当前的错误，还提高了代码的健壮性和性能。