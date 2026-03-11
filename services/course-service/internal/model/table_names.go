package model

// TableNames 表名常量
const (
	// 课程服务表名
	TableCourses        = "courses"
	TableChapters       = "chapters"
	TableLessons        = "lessons"
	TableEnrollments    = "enrollments"
	TableCategories     = "categories"
	TableLessonProgress = "lesson_progress"
	TableLearningNotes  = "learning_notes"
	TableQuizResults    = "quiz_results"
	TableStudyRecords   = "study_records"
	TableCourseProgress = "course_progress"
	TableComments       = "comments"
	TableRatings        = "ratings"
	TableClasses        = "classes"
	TableScoreRecords   = "score_records"

	// 订单服务表名
	TableOrders     = "orders"
	TableOrderItems = "order_items"

	// 用户服务表名
	TableTeacherProfiles = "teacher_profiles"
	TableUsers           = "users"
)

// TableNameProvider 表名提供者接口
type TableNameProvider interface {
	// GetTableName 获取表名
	GetTableName() string
	// GetFullTableName 获取完整表名（包含数据库名）
	GetFullTableName(databaseName string) string
}

// BaseTableName 基础表名结构
type BaseTableName struct {
	tableName string
}

// NewBaseTableName 创建基础表名实例
func NewBaseTableName(tableName string) *BaseTableName {
	return &BaseTableName{
		tableName: tableName,
	}
}

// GetTableName 获取表名
func (b *BaseTableName) GetTableName() string {
	return b.tableName
}

// GetFullTableName 获取完整表名（包含数据库名）
func (b *BaseTableName) GetFullTableName(databaseName string) string {
	if databaseName != "" {
		return databaseName + "." + b.tableName
	}
	return b.tableName
}

// CourseTableName 课程表名
type CourseTableName struct {
	*BaseTableName
}

// NewCourseTableName 创建课程表名实例
func NewCourseTableName() *CourseTableName {
	return &CourseTableName{
		BaseTableName: NewBaseTableName(TableCourses),
	}
}

// ChapterTableName 章节表名
type ChapterTableName struct {
	*BaseTableName
}

// NewChapterTableName 创建章节表名实例
func NewChapterTableName() *CourseTableName {
	return &CourseTableName{
		BaseTableName: NewBaseTableName(TableChapters),
	}
}

// LessonTableName 课时表名
type LessonTableName struct {
	*BaseTableName
}

// NewLessonTableName 创建课时表名实例
func NewLessonTableName() *LessonTableName {
	return &LessonTableName{
		BaseTableName: NewBaseTableName(TableLessons),
	}
}

// EnrollmentTableName 报名表名
type EnrollmentTableName struct {
	*BaseTableName
}

// NewEnrollmentTableName 创建报名表名实例
func NewEnrollmentTableName() *EnrollmentTableName {
	return &EnrollmentTableName{
		BaseTableName: NewBaseTableName(TableEnrollments),
	}
}

// CategoryTableName 分类表名
type CategoryTableName struct {
	*BaseTableName
}

// NewCategoryTableName 创建分类表名实例
func NewCategoryTableName() *CategoryTableName {
	return &CategoryTableName{
		BaseTableName: NewBaseTableName(TableCategories),
	}
}
