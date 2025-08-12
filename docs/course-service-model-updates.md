# 课程服务 - 模型和仓库更新文档

## 概述

本文档记录了为支持获取学生近期课程和课程进度功能而进行的模型和仓库层更新。

## 新增模型

### Class 模型

**文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/model/class.go`

**用途**: 表示课程的具体上课实例

**结构体定义**: 
```go
package model

import (
	"time"
)

// Class 课程实体
type Class struct {
	ID         int64     `gorm:"primaryKey" json:"id"`
	CourseID   int64     `gorm:"index" json:"course_id"`
	Title      string    `json:"title"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	Location   string    `json:"location"`
	TeacherID  int64     `gorm:"index" json:"teacher_id"`
	Status     string    `json:"status"` // scheduled, ongoing, completed, cancelled
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// 关联关系
	Course  *Course `gorm:"foreignKey:CourseID" json:"course,omitempty"`
	Teacher *User   `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
}
```

### CourseProgress 模型

**文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/model/course_progress.go`

**用途**: 表示学生的课程进度信息

**结构体定义**: 
```go
package model

// CourseProgress 课程进度实体
type CourseProgress struct {
	CourseID    int64   `json:"course_id"`
	CourseName  string  `json:"course_name"`
	TeacherName string  `json:"teacher_name"`
	Progress    float64 `json:"progress"` // 进度百分比，0-100
}
```

## 仓库层更新

### 新增方法

1. **GetUpcomingClasses**
   - **用途**: 获取学生近期课程
   - **文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/repository/course_repository.go`
   - **方法签名**: `GetUpcomingClasses(ctx context.Context, studentID int64, page, pageSize int) ([]*model.Class, int64, error)`
   - **实现逻辑**: 关联查询enrollments和classes表，筛选出学生已报名且即将开始的课程

2. **GetCourseProgress**
   - **用途**: 获取学生课程进度
   - **文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/repository/course_repository.go`
   - **方法签名**: `GetCourseProgress(ctx context.Context, studentID int64, page, pageSize int) ([]*model.CourseProgress, int64, error)`
   - **实现逻辑**: 关联查询enrollments、courses和users表，获取学生的课程进度信息

## 服务层更新

### 新增方法

1. **GetUpcomingClasses**
   - **用途**: 获取学生近期课程
   - **文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/service/course_service.go`
   - **方法签名**: `GetUpcomingClasses(ctx context.Context, studentID int64, page, pageSize int) ([]*model.Class, int64, error)`
   - **实现逻辑**: 调用repository层的同名方法

2. **GetCourseProgress**
   - **用途**: 获取学生课程进度
   - **文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/service/course_service.go`
   - **方法签名**: `GetCourseProgress(ctx context.Context, studentID int64, page, pageSize int) ([]*model.CourseProgress, int64, error)`
   - **实现逻辑**: 调用repository层的同名方法

## 处理器层更新

### 新增方法

1. **GetUpcomingClasses**
   - **用途**: 处理获取学生近期课程的HTTP请求
   - **文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/handler/course_handler.go`
   - **路由**: `/api/v1/courses/students/:student_id/upcoming-classes`

2. **GetCourseProgress**
   - **用途**: 处理获取学生课程进度的HTTP请求
   - **文件路径**: `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/handler/course_handler.go`
   - **路由**: `/api/v1/courses/students/:student_id/course-progress`

## 数据库表结构

### 需要创建的表

如果数据库中不存在以下表，请创建它们：

1. **classes表**
```sql
CREATE TABLE classes (
	id BIGINT PRIMARY KEY AUTO_INCREMENT,
	course_id BIGINT NOT NULL,
	title VARCHAR(255) NOT NULL,
	start_time DATETIME NOT NULL,
	end_time DATETIME NOT NULL,
	location VARCHAR(255),
	teacher_id BIGINT NOT NULL,
	status VARCHAR(50) NOT NULL DEFAULT 'scheduled',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	FOREIGN KEY (course_id) REFERENCES courses(id),
	FOREIGN KEY (teacher_id) REFERENCES users(id)
);
```

2. **user_lesson_progress表** (如果不存在)
```sql
CREATE TABLE user_lesson_progress (
	id BIGINT PRIMARY KEY AUTO_INCREMENT,
	user_id BIGINT NOT NULL,
	lesson_id BIGINT NOT NULL,
	progress INT NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	FOREIGN KEY (user_id) REFERENCES users(id),
	FOREIGN KEY (lesson_id) REFERENCES lessons(id),
	UNIQUE KEY unique_user_lesson (user_id, lesson_id)
);
```