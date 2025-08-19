# 课程服务测试文档

## 测试结构

本项目的测试采用Go标准库的`testing`包，并使用`testify`库进行断言和模拟。测试文件组织如下：

```
/test
  /unit
    /handler
      course_handler_test.go   # 课程HTTP处理器测试
      category_handler_test.go # 分类HTTP处理器测试
    /grpc
      course_server_test.go    # 课程gRPC服务测试
    /service                   # 服务层测试（待实现）
    /repository                # 仓库层测试（待实现）
  /integration                 # 集成测试（待实现）
  /e2e                         # 端到端测试（待实现）
```

## 已实现的测试用例

### HTTP接口测试

#### 课程接口测试 (`course_handler_test.go`)
- `TestCreateCourse`: 测试创建课程接口
- `TestGetCourseList`: 测试获取课程列表接口
- `TestGetCourseByID`: 测试获取课程详情接口
- 更多接口测试待实现...

#### 分类接口测试 (`category_handler_test.go`)
- `TestCreateCategory`: 测试创建分类接口
- `TestGetCategoryList`: 测试获取分类列表接口
- `TestGetCategoryByID`: 测试获取分类详情接口
- 更多接口测试待实现...

### gRPC接口测试

#### 课程服务测试 (`course_server_test.go`)
- `TestCreateCourse`: 测试创建课程gRPC方法
- `TestGetCourseList`: 测试获取课程列表gRPC方法
- `TestGetCourseByID`: 测试获取课程详情gRPC方法
- 更多接口测试待实现...

## 如何运行测试

### 运行所有测试

在项目根目录执行以下命令：

```bash
# 运行所有测试
go test -v ./test/...

# 运行单元测试
go test -v ./test/unit/...

# 运行特定包的测试
go test -v ./test/unit/handler
```

### 运行单个测试用例

```bash
# 运行特定测试函数
go test -v ./test/unit/handler -run TestCreateCourse
```

## 测试依赖

测试依赖以下库：
- `github.com/stretchr/testify`: 提供断言和模拟功能
- `github.com/gin-gonic/gin`: HTTP框架
- `google.golang.org/grpc`: gRPC框架

## 测试规范

1. 所有测试用例使用模拟对象(`mock`)来隔离测试目标与外部依赖
2. 测试用例应包含正常场景、边界条件和错误场景
3. 测试函数命名格式为`TestXxx`，其中`Xxx`是被测试的函数或功能
4. 每个测试用例应独立执行，不依赖其他测试的结果
5. 断言应明确、具体，避免使用过于宽泛的断言

## 待实现的测试

1. 服务层测试
2. 仓库层测试
3. 集成测试
4. 端到端测试
5. 更多HTTP和gRPC接口测试用例

## 测试覆盖率

使用以下命令生成测试覆盖率报告：

```bash
# 生成覆盖率报告
go test -coverprofile=coverage.out ./test/...
\# 查看覆盖率报告
go tool cover -html=coverage.out
```