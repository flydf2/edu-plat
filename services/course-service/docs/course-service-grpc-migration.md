# 课程服务(HTTP到gRPC)迁移文档

## 一、迁移背景与目标

### 背景
原课程服务使用HTTP协议提供API接口，但随着系统规模扩大和性能需求提升，HTTP接口在高并发场景下逐渐暴露出性能瓶颈。同时，为了统一服务间通信协议，提升系统整体可维护性，决定将课程服务的HTTP接口迁移至gRPC。

### 目标
1. 将所有HTTP接口转换为gRPC方法
2. 保持原有业务逻辑不变
3. 提升服务性能和可扩展性
4. 统一服务间通信协议

## 二、迁移范围

本次迁移覆盖了课程服务的所有HTTP接口，包括：
- 课程管理(创建、获取、更新、删除、搜索等)
- 章节与课时管理
- 学员报名与退课
- 学习统计与进度跟踪
- 分类管理

## 三、主要变更

### 1. 服务定义变更
- 创建了`course.proto`文件，定义了课程、章节、课时、报名等消息结构
- 定义了`CourseService`服务，包含24个RPC方法，对应原HTTP接口的所有功能

### 2. 代码结构变更
- 新增`internal/grpc/proto`目录，存放Proto文件和代码生成脚本
- 新增`internal/grpc/server_impl.go`文件，实现gRPC服务接口
- 新增`cmd/grpc-server/main.go`文件，用于启动gRPC服务器
- 保留原有的服务层和数据访问层代码，实现逻辑复用

### 3. 接口对比

| HTTP接口 | gRPC方法 | 说明 |
|---------|---------|-----|
| POST /api/courses | CreateCourse | 创建课程 |
| GET /api/courses | GetCourseList | 获取课程列表 |
| GET /api/courses/{id} | GetCourseByID | 获取课程详情 |
| PUT /api/courses/{id} | UpdateCourse | 更新课程 |
| DELETE /api/courses/{id} | DeleteCourse | 删除课程 |
| PUT /api/courses/{id}/status | UpdateCourseStatus | 更新课程状态 |
| GET /api/courses/search | SearchCourses | 搜索课程 |
| GET /api/courses/date-range | GetCoursesByDateRange | 按日期范围查询课程 |
| GET /api/courses/{id}/chapters | GetChaptersByCourseID | 获取课程章节 |
| GET /api/chapters/{id}/lessons | GetLessonsByChapterID | 获取章节下的课时 |
| POST /api/enrollments | EnrollCourse | 学员报名课程 |
| DELETE /api/enrollments | UnEnrollCourse | 取消报名课程 |
| GET /api/enrollments/check | CheckEnrollment | 检查学员是否已报名课程 |
| GET /api/users/{id}/enrollments | GetUserEnrollments | 获取学员已报名课程 |
| GET /api/courses/recommended | GetRecommendedCourses | 获取推荐课程 |
| GET /api/courses/{id}/students | GetCourseStudents | 获取课程报名的学生用户信息 |
| GET /api/teachers/{id}/students | GetTeacherCourseStudents | 获取指定老师所有课程的学生信息 |
| GET /api/students/{id}/enrollments | GetStudentEnrollments | 获取指定学生的所有报课信息 |
| GET /api/students/{id}/stats | GetLearningStats | 获取学生学习统计 |
| GET /api/students/{id}/average-score | GetStudentAverageScore | 获取学生平均成绩 |
| GET /api/students/{id}/upcoming-classes | GetUpcomingClasses | 获取学生近期课程 |
| GET /api/students/{id}/progress | GetCourseProgress | 获取学生课程进度 |

## 四、使用指南

### 1. 服务启动
使用以下命令启动gRPC服务器：
```bash
cd /System/Volumes/Data/webcode/service-edt-plat/services/course-service
go run cmd/grpc-server/main.go --port=50051
```

### 2. 客户端调用示例

#### Go客户端示例
```go
package main

import (
	"context"
	"log"

	"google.golang.org/grpc"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/grpc/server"
)

func main() {
	// 连接服务器
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	client := server.NewCourseServiceClient(conn)

	// 调用GetCourseByID方法
	resp, err := client.GetCourseByID(context.Background(), &server.GetCourseByIDRequest{
		Id: 1,
	})
	if err != nil {
		log.Fatalf("Failed to get course: %v", err)
	}

	log.Printf("Course: %+v", resp)
}
```

## 五、注意事项

1. gRPC默认使用Protocol Buffers进行序列化，客户端和服务端必须使用相同版本的Proto定义
2. gRPC不支持浏览器直接访问，需要通过网关或其他方式进行转换
3. 启动服务前，请确保已生成最新的gRPC代码
4. 服务启动后，可以使用`grpcurl`工具进行调试

## 六、后续建议

1. 编写单元测试和集成测试，确保服务稳定性
2. 实现服务注册与发现，提升系统可扩展性
3. 考虑添加监控和日志系统，便于问题排查
4. 对于高并发接口，考虑添加限流和熔断机制
5. 持续优化服务性能，根据实际运行情况进行调整