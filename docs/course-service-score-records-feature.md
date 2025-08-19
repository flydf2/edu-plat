# 课程服务 - 成绩记录功能开发文档

## 功能概述
为course-service添加了成绩记录功能，包括成绩记录模型、数据库迁移以及相应的集成配置。此功能允许存储和管理学生在课程中的各项成绩记录。

## 修改文件列表
1. `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/internal/model/score_record.go` - 添加成绩记录模型
2. `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/migrations/20231215100000_create_score_records_table.go` - 添加成绩记录表迁移
3. `/System/Volumes/Data/webcode/service-edt-plat/services/course-service/cmd/http/main.go` - 启用数据库迁移
4. `/System/Volumes/Data/webcode/service-edt-plat/docs/course-service-score-records-feature.md` (本文件)

## 详细修改内容

### 1. 成绩记录模型
创建了`score_record.go`文件，定义了`ScoreRecord`模型，包含以下字段：
- `ID`: 主键
- `StudentID`: 学生ID
- `CourseID`: 课程ID
- `LessonID`: 课时ID
- `Score`: 成绩
- `Type`: 成绩类型（如考试、作业、测验等）

```go
package model

import (
	"time"

	"gorm.io/gorm"
)

// ScoreRecord 成绩记录模型
type ScoreRecord struct {
	base
	ID        int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	StudentID int64   `gorm:"index:idx_student_id" json:"student_id"`
	CourseID  int64   `gorm:"index:idx_course_id" json:"course_id"`
	LessonID  int64   `gorm:"index:idx_lesson_id" json:"lesson_id,omitempty"`
	Score     float64 `gorm:"type:decimal(5,2)" json:"score"`
	Type      string  `gorm:"size:50" json:"type"` // 例如: exam, assignment, quiz
}

// TableName 设置表名
func (ScoreRecord) TableName() string {
	return "score_records"
}
```

### 2. 数据库迁移
创建了`20231215100000_create_score_records_table.go`文件，包含：
- `RunMigrationsScoreRecords`函数：自动迁移创建score_records表
- `addScoreRecordsIndexes`函数：为score_records表添加索引

```go
package migrations

import (
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"gorm.io/gorm"
)

// RunMigrationsScoreRecords 使用GORM运行score_records表的数据库迁移
func RunMigrationsScoreRecords(db *gorm.DB) error {
	// 自动迁移创建表
	if err := db.AutoMigrate(&model.ScoreRecord{}); err != nil {
		return fmt.Errorf("failed to auto-migrate score_records table: %v", err)
	}

	// 添加索引
	if err := addScoreRecordsIndexes(db); err != nil {
		return fmt.Errorf("failed to add indexes to score_records table: %v", err)
	}

	return nil
}

// addScoreRecordsIndexes 为score_records表添加索引
func addScoreRecordsIndexes(db *gorm.DB) error {
	// 为score_records表添加索引
	if err := db.Exec("ALTER TABLE score_records ADD INDEX idx_student_id (student_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("ALTER TABLE score_records ADD INDEX idx_course_id (course_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("ALTER TABLE score_records ADD INDEX idx_lesson_id (lesson_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("ALTER TABLE score_records ADD INDEX idx_type (type)").Error; err != nil {
		return err
	}

	// 添加复合索引
	if err := db.Exec("ALTER TABLE score_records ADD UNIQUE INDEX idx_student_course_lesson (student_id, course_id, lesson_id)").Error; err != nil {
		return err
	}

	return nil
}
```

### 3. 启用数据库迁移
修改了`main.go`文件，取消了原有迁移代码的注释，并添加了新的成绩记录迁移函数调用：

```go
// 运行数据库迁移
if err := migrations.RunMigrations(db); err != nil {
	logger.Fatal("Failed to run database migrations", zap.Error(err))
}
if err := migrations.RunMigrationsScoreRecords(db); err != nil {
	logger.Fatal("Failed to run score records migrations", zap.Error(err))
}
logger.Info("Database migrations completed successfully")
```

## 注意事项
1. 启动服务时会自动执行数据库迁移，创建score_records表并添加索引
2. 成绩记录模型中的`Type`字段用于区分成绩类型，可根据实际需求扩展
3. 复合索引`idx_student_course_lesson`确保每个学生在每个课程的每个课时只能有一条成绩记录
4. 如需使用成绩记录功能，还需要在服务层和控制器层添加相应的接口实现