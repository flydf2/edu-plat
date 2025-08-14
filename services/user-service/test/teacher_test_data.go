package test

import (
	"time"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
)

// TeacherTestData 教师测试数据
var TeacherTestData = struct {
	TeacherProfile      *model.TeacherProfile
	TeacherCourseStats  []*model.TeacherCourseStats
	EducationDetails    []model.EducationDetail
	Certificates        []model.Certificate
	Awards              []model.Award
	TeachingHistory     []model.TeachingExperience
}{
	TeacherProfile: &model.TeacherProfile{
		UserID:         1001,
		RealName:       "张三",
		AvatarURL:      "https://picsum.photos/120/120?random=1",
		Email:          "teacher@example.com",
		Phone:          "13800138000",
		Location:       "北京，中国",
		Introduction:   "10年教学经验，专注于编程和数学教育，致力于培养学生的逻辑思维和创新能力。",
		Education:      "硕士",
		Major:          "计算机科学与技术",
		University:     "北京大学",
		ExperienceYears: 10,
		HourlyRate:     200,
		Subjects:       model.JSONArray{"编程", "数学", "数据科学", "人工智能"},
		EducationDetails: model.EducationDetails{
			{
				Degree:         "硕士",
				School:         "北京大学",
				Major:          "计算机科学与技术",
				GraduationYear: "2018",
				GPA:            "3.8/4.0",
				Honors:         model.JSONArray{"优秀毕业生", "国家奖学金", "ACM竞赛金牌"},
			},
			{
				Degree:         "学士",
				School:         "清华大学",
				Major:          "软件工程",
				GraduationYear: "2016",
				GPA:            "3.9/4.0",
				Honors:         model.JSONArray{"校级三好学生", "数学建模竞赛一等奖"},
			},
		},
		Certificates: model.Certificates{
			{
				Name:       "教师资格证",
				Issuer:     "教育部",
				IssueDate:  "2019-03-15",
				ExpiryDate: nil,
				CredentialID: "T2019001234",
			},
			{
				Name:       "PMP项目管理认证",
				Issuer:     "PMI",
				IssueDate:  "2020-06-20",
				ExpiryDate: func() *string { s := "2023-06-20"; return &s }(),
				CredentialID: "PMP1234567",
			},
			{
				Name:       "AWS认证解决方案架构师",
				Issuer:     "Amazon Web Services",
				IssueDate:  "2021-09-10",
				ExpiryDate: func() *string { s := "2024-09-10"; return &s }(),
				CredentialID: "AWS-ASA-2021-12345",
			},
		},
		Awards: model.Awards{
			{
				Name:        "优秀教师奖",
				Issuer:      "某教育机构",
				Year:        "2022",
				Description: "表彰在教学质量和学生满意度方面的卓越表现",
			},
			{
				Name:        "最佳课程设计奖",
				Issuer:      "在线教育峰会",
				Year:        "2021",
				Description: "《Python数据分析》课程被评为年度最佳在线课程",
			},
			{
				Name:        "技术创新奖",
				Issuer:      "科技公司",
				Year:        "2019",
				Description: "在AI教育应用方面的突出贡献",
			},
		},
		TeachingHistory: model.TeachingHistory{
			{
				Position:    "高级讲师",
				Institution: "某知名在线教育平台",
				Duration:    "2019年至今",
				Description: "负责编程和数学课程的设计与教学，累计培养学生超过1000人",
				Achievements: model.JSONArray{"课程满意度达95%", "学生就业率提升30%", "开发5门精品课程"},
			},
			{
				Position:    "软件工程师/兼职讲师",
				Institution: "某科技公司",
				Duration:    "2016-2019年",
				Description: "负责核心产品开发，同时为内部员工提供技术培训",
				Achievements: model.JSONArray{"技术分享50+场", "培训新员工200+人", "获得技术专家认证"},
			},
		},
		Skills:           model.JSONArray{"算法设计", "数据结构", "机器学习", "Web开发", "移动应用开发"},
		Languages:        model.JSONArray{"中文（母语）", "英语（流利）", "日语（基础）"},
		ResearchInterests: model.JSONArray{"人工智能教育应用", "在线教育技术", "学习行为分析", "个性化学习系统"},
		Publications:     model.JSONArray{"《现代编程教学方法论》2023年教育科学出版社", "《AI驱动的个性化学习系统研究》2022年计算机教育期刊", "《在线编程教育最佳实践》2021年教育技术前沿"},
		LinkedIn:         "https://linkedin.com/in/zhangsan-teacher",
		Website:          "https://teachers-zhangsan.com",
		WeChat:           "teacher_wechat",
		TeachingPhilosophy: "每个学生都有独特的学习路径，教师的责任是发现并引导他们找到最适合自己的学习方式",
		TeachingStyle:    "互动式教学，注重实践，通过项目驱动学习",
	},
	TeacherCourseStats: []*model.TeacherCourseStats{
		{
			TeacherID:      1001,
			CourseName:     "JavaScript基础",
			Students:       30,
			CompletionRate: 85,
			Rating:         4.7,
		},
		{
			TeacherID:      1001,
			CourseName:     "React实战",
			Students:       25,
			CompletionRate: 78,
			Rating:         4.9,
		},
		{
			TeacherID:      1001,
			CourseName:     "算法与数据结构",
			Students:       40,
			CompletionRate: 65,
			Rating:         4.6,
		},
		{
			TeacherID:      1001,
			CourseName:     "Python入门",
			Students:       25,
			CompletionRate: 90,
			Rating:         4.8,
		},
	},
}