# 用户服务 - 模型类型转换问题修复记录

## 问题描述

在更新教师资料时出现了类型转换错误：
```
sql: converting argument $19 type: unsupported type model.EducationDetail, a struct
```

这个错误发生在尝试将`TeacherProfile`模型中的自定义复合类型（如`EducationDetails`、`Certificates`等）保存到数据库时。这些类型没有实现`driver.Valuer`和`sql.Scanner`接口，导致GORM无法正确地进行类型转换。

## 解决方案

为以下自定义类型添加了`driver.Valuer`和`sql.Scanner`接口实现：

1. `EducationDetails`
2. `Certificates`
3. `Awards`
4. `TeachingHistory`

每个类型的实现模式如下（以`EducationDetails`为例）：

```go
// Value 实现driver.Valuer接口
func (e EducationDetails) Value() (driver.Value, error) {
    return json.Marshal(e)
}

// Scan 实现sql.Scanner接口
func (e *EducationDetails) Scan(value interface{}) error {
    bytes, ok := value.([]byte)
    if !ok {
        return nil
    }
    return json.Unmarshal(bytes, e)
}
```

## 实现细节

这些接口实现允许GORM：
1. 在将数据保存到数据库时，通过`Value`方法将自定义类型序列化为JSON字符串
2. 在从数据库读取数据时，通过`Scan`方法将JSON字符串反序列化为自定义类型

## 修复文件

修改了以下文件：
- <mcfile name="teacher_profile.go" path="/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/model/teacher_profile.go"></mcfile>

## 修复时间

2025年8月15日