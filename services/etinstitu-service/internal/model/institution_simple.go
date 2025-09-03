package model

import (
	"time"

	"gorm.io/gorm"
)

// InstitutionSimple 简化的机构模型定义，不依赖其他模型
type InstitutionSimple struct {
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
}

// TableName 设置表名
func (InstitutionSimple) TableName() string {
	return "etinstitu_service_institutions"
}
