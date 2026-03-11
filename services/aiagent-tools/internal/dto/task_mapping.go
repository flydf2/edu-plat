package dto

type TaskMappingRequest struct {
	NaturalLanguage string `json:"natural_language"`
	Model           string `json:"model,omitempty"`
}

type TaskMappingResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    TaskMapping `json:"data"`
}

type TaskMapping struct {
	TaskName         string  `json:"taskName"`
	TaskType         string  `json:"taskType"`
	TeachingMethod   string  `json:"teachingMethod"`
	CourseType       string  `json:"courseType"`
	Subject          string  `json:"subject"`
	Grade            string  `json:"grade"`
	Difficulty       string  `json:"difficulty"`
	StudentCount     int     `json:"studentCount"`
	RewardAmount     float64 `json:"rewardAmount"`
	PriceUnit        string  `json:"priceUnit"`
	StartDate        string  `json:"startDate"`
	EndDate          string  `json:"endDate"`
	ClassDuration    int     `json:"classDuration"`
	ClassFrequency   string  `json:"classFrequency"`
	ClassTime        string  `json:"classTime"`
	ClassAddress     string  `json:"classAddress"`
	TaskDescription  string  `json:"taskDescription"`
	TaskRequirements string  `json:"taskRequirements"`
	PaymentMethod    string  `json:"paymentMethod"`
	TeachingGoal     string  `json:"teachingGoal"`
	TeachingApproach string  `json:"teachingApproach"`
	TeachingPromise  string  `json:"teachingPromise"`
}
