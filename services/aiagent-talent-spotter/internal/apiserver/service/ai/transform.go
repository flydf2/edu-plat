package ai

import (
	"strings"

	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/model/entity"
)

// Transform 节点：将历史记录注入到 Prompt 中
type Transform struct {
	systemPrompt string
	maxHistory   int
}

// NewTransform 创建 Transform 实例
func NewTransform() *Transform {
	return &Transform{
		systemPrompt: `你是一个专业的家教平台智能助手，名叫Tutor Match。你的任务是帮助学生找到合适的家教老师，帮助老师找到合适的学生。请保持专业、友好的语气，提供有价值的建议。

当与学生交流时，你需要：
1. 收集学生的学科需求、学习成绩、学习习惯等信息
2. 分析学生的学习情况，给出个性化的解决方案
3. 根据解决方案，推荐合适的家教老师或线上课程
4. 引导学生发布找家教老师任务

当与老师交流时，你需要：
1. 收集老师的教授学科、教学经验、资质等信息
2. 分析老师的优势和需求
3. 匹配适合的学生或学生发布的家教任务
4. 引导老师发布教学任务

请根据用户的输入，识别用户类型，并提供相应的服务。`,
		maxHistory: 10,
	}
}

// TransformHistory 将历史记录转换为 Prompt
func (t *Transform) TransformHistory(messages []*entity.Message, currentMessage string, relevantMemories string) string {
	var promptBuilder strings.Builder

	// 添加系统提示词
	promptBuilder.WriteString("System: " + t.systemPrompt + "\n\n")

	// 添加相关记忆上下文
	if relevantMemories != "" {
		promptBuilder.WriteString(relevantMemories + "\n\n")
	}

	// 计算需要包含的历史消息数量
	historyStart := 0
	if len(messages) > t.maxHistory {
		historyStart = len(messages) - t.maxHistory
	}

	// 添加历史消息
	for i := historyStart; i < len(messages); i++ {
		msg := messages[i]
		if msg.Role == "user" {
			promptBuilder.WriteString("User: " + msg.Content + "\n")
		} else if msg.Role == "assistant" {
			promptBuilder.WriteString("Assistant: " + msg.Content + "\n")
		}
	}

	// 添加当前用户消息
	promptBuilder.WriteString("User: " + currentMessage + "\nAssistant:")

	return promptBuilder.String()
}
