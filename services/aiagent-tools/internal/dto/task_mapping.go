package dto

type TaskMappingRequest struct {
	NaturalLanguage string `json:"natural_language"`
}

type TaskMappingResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    TaskMapping `json:"data"`
}

type TaskMapping struct {
	TaskName     string `json:"任务名称"`
	TaskType     string `json:"任务类型"`
	TeachingMode string `json:"教学方式"`
	CourseType   string `json:"课程类型"`
	Subject      string `json:"学科"`
	Grade        string `json:"年级"`
	Difficulty   string `json:"难度"`
	StudentCount int    `json:"学生人数"`
	RewardAmount float64 `json:"奖励金额"`
	PriceUnit    string `json:"价格单位"`
	StartDate    string `json:"开始日期"`
	EndDate      string `json:"截止日期"`
	ClassDuration int    `json:"课时时长"`
	ClassFrequency string `json:"上课频率"`
	ClassTime    string `json:"上课时间"`
	ClassAddress string `json:"上课地址"`
	TaskDescription string `json:"任务描述"`
	TaskRequirements string `json:"任务要求"`
	PaymentMethod string `json:"支付方式"`
	TeachingGoal  string `json:"教学目标"`
	TeachingMethod string `json:"教学方法"`
	TeachingCommitment string `json:"教学承诺"`
}
