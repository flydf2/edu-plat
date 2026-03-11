package model

import (
	"time"

	"gorm.io/gorm"
)

// Institution 机构模型定义
type Institution struct {
	ID                 uint           `json:"id" gorm:"primarykey"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`
	DeletedAt          gorm.DeletedAt `json:"deletedAt" gorm:"index"`
	Name               string         `json:"name" gorm:"column:name;type:varchar(50);not null;uniqueIndex:idx_name"`
	ShortName          string         `json:"shortName" gorm:"column:short_name;type:varchar(20);"`
	Type               string         `json:"type" gorm:"column:type;type:varchar(20);not null;default:'training'"`
	Level              string         `json:"level" gorm:"column:level;type:varchar(20);not null;default:'intermediate'"`
	Phone              string         `json:"phone" gorm:"column:phone;type:varchar(20);not null;uniqueIndex:idx_phone"`
	Email              string         `json:"email" gorm:"column:email;type:varchar(100);uniqueIndex:idx_email"`
	Website            string         `json:"website" gorm:"column:website;type:varchar(255);"`
	EstablishmentYear  int            `json:"establishmentYear" gorm:"column:establishment_year;"`
	Scale              string         `json:"scale" gorm:"column:scale;type:varchar(20);not null;default:'medium'"`
	Status             string         `json:"status" gorm:"column:status;type:varchar(20);not null;default:'normal'"`
	Province           string         `json:"province" gorm:"column:province;type:varchar(20);not null;"`
	City               string         `json:"city" gorm:"column:city;type:varchar(20);not null;"`
	District           string         `json:"district" gorm:"column:district;type:varchar(20);not null;"`
	Street             string         `json:"street" gorm:"column:street;type:varchar(100);not null;"`
	Address            string         `json:"address" gorm:"column:address;type:varchar(200);not null;"`
	Longitude          float64        `json:"longitude" gorm:"column:longitude;type:decimal(10,6);"`
	Latitude           float64        `json:"latitude" gorm:"column:latitude;type:decimal(10,6);"`
	Description        string         `json:"description" gorm:"column:description;type:text;not null;"`
	Advantages         string         `json:"advantages" gorm:"column:advantages;type:text;"`
	RecruitmentScope   string         `json:"recruitmentScope" gorm:"column:recruitment_scope;type:text;"`
	BusinessLicense    string         `json:"businessLicense" gorm:"column:business_license;type:varchar(255);not null;"`
	LegalPerson        string         `json:"legalPerson" gorm:"column:legal_person;type:varchar(50);not null;"`
	ContactPersonPhone string         `json:"contactPersonPhone" gorm:"column:contact_person_phone;type:varchar(20);not null;"`
	BusinessHours      string         `json:"businessHours" gorm:"column:business_hours;type:varchar(200);"`
	CoverImage         string         `json:"coverImage" gorm:"column:cover_image;type:varchar(255);not null;"`
	Logo               string         `json:"logo" gorm:"column:logo;type:varchar(255);"`
	IsHot              bool           `json:"isHot" gorm:"column:is_hot;type:bool;default:false;index:idx_is_hot"`
	IsRecommended      bool           `json:"isRecommended" gorm:"column:is_recommended;type:bool;default:false;index:idx_is_recommended"`
	Rating             float64        `json:"rating" gorm:"column:rating;type:decimal(3,2);default:4.0;index:idx_rating"`
	SortWeight         int            `json:"sortWeight" gorm:"column:sort_weight;type:int;default:50;index:idx_sort_weight"`
	// 统计字段
	CourseCount  int `json:"courseCount" gorm:"column:course_count;type:int;default:0"`
	ReviewCount  int `json:"reviewCount" gorm:"column:review_count;type:int;default:0"`
	TeacherCount int `json:"teacherCount" gorm:"column:teacher_count;type:int;default:0"`
	StudentCount int `json:"studentCount" gorm:"column:student_count;type:int;default:0"`
	// 临时字段，不存储到数据库
	Distance float64 `json:"distance" gorm:"-"`
}

// InstitutionQueryParams 机构查询参数
type InstitutionQueryParams struct {
	PageNum       int     `json:"pageNum" form:"pageNum"`
	PageSize      int     `json:"pageSize" form:"pageSize"`
	Name          string  `json:"name" form:"name"`
	Type          string  `json:"type" form:"type"`
	Status        string  `json:"status" form:"status"`
	MinRating     float64 `json:"minRating" form:"minRating"`
	Province      string  `json:"province" form:"province"`
	City          string  `json:"city" form:"city"`
	District      string  `json:"district" form:"district"`
	IsHot         bool    `json:"isHot" form:"isHot"`
	IsRecommended bool    `json:"isRecommended" form:"isRecommended"`
	SortBy        string  `json:"sortBy" form:"sortBy"`
	SortOrder     string  `json:"sortOrder" form:"sortOrder"`
}

// BeforeCreate 钩子函数，在创建前设置默认值
func (i *Institution) BeforeCreate(tx *gorm.DB) (err error) {
	if i.Rating == 0 {
		i.Rating = 4.0
	}
	if i.SortWeight == 0 {
		i.SortWeight = 50
	}
	if i.Status == "" {
		i.Status = "normal"
	}
	return
}

// TableName 设置表名
func (Institution) TableName() string {
	return "etinstitu_service_institutions"
}
