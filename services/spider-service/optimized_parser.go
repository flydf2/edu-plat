package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// 优化的解析函数，结合关键字匹配和DOM解析
func extractNameOptimized(html string) string {
	// 策略1: 从标题提取（关键字匹配）
	if nameMatch := regexp.MustCompile(`<title[^>]*>([^<]+)</title>`).FindStringSubmatch(html); len(nameMatch) > 1 {
		title := nameMatch[1]
		if strings.Contains(title, "教员") {
			// 尝试提取姓名
			if teacherMatch := regexp.MustCompile(`([^_\-]+教员)`).FindStringSubmatch(title); len(teacherMatch) > 1 {
				return strings.TrimSpace(teacherMatch[1])
			}
			return strings.TrimSpace(title)
		}
	}

	// 策略2: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>([^<]*<span[^>]*>[^<]+</span>[^<]*)</td>`,
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			// 清理HTML标签
			cleanText := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(match[1], "")
			return strings.TrimSpace(cleanText)
		}
	}

	// 策略3: 查找包含"姓名"的标签对（关键字匹配）
	if nameMatch := regexp.MustCompile(`姓名[：:]\s*([^<>\n]+)`).FindStringSubmatch(html); len(nameMatch) > 1 {
		return strings.TrimSpace(nameMatch[1])
	}

	return ""
}

func extractGenderOptimized(html string) string {
	// 策略1: 从姓名行中提取性别（DOM解析）
	patterns := []string{
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>[^<]*<span[^>]*>([男女])</span></td>`,
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>[^<]*([男女])</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return match[1]
		}
	}

	// 策略2: 关键字匹配
	genderPatterns := []string{
		`性别[：:]\s*([男女])`,
		`性别\s*([男女])`,
		`([男女])性`,
		`([男女])`,
	}

	for _, pattern := range genderPatterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return match[1]
		}
	}

	return ""
}

func extractUniversityOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>高校[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>高校[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`高校[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractMajorOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>专业[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>专业[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`专业[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractSubjectsOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>可教授科目[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>教授科目[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			// 清理HTML标签
			cleanText := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(match[1], "")
			return strings.TrimSpace(cleanText)
		}
	}

	// 策略2: 关键字匹配
	subjectPatterns := []string{
		`教授科目[：:]\s*([^<>\n]+?)(?:</|$)`,
		`教授科目\s*([^<>\n]+?)(?:</|$)`,
		`科目[：:]\s*([^<>\n]+?)(?:</|$)`,
	}

	for _, pattern := range subjectPatterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	return ""
}

func extractSalaryOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>薪水要求[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>薪水要求[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			// 清理HTML标签
			cleanText := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(match[1], "")
			return strings.TrimSpace(cleanText)
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`薪水要求[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractLocationOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>授课地点[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>地点[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	locationPatterns := []string{
		`授课地点[：:]\s*([^<>\n]+?)(?:</|$)`,
		`授课地点\s*([^<>\n]+?)(?:</|$)`,
		`地点[：:]\s*([^<>\n]+?)(?:</|$)`,
	}

	for _, pattern := range locationPatterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	return ""
}

func extractTeacherIDOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>教员编号[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>教员编号[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	idPatterns := []string{
		`教员编号[：:]\s*([^<>\n]+?)(?:</|$)`,
		`(\d+)号教员`,
	}

	for _, pattern := range idPatterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	return ""
}

func extractProvinceOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>来自省份[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>来自省份[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`来自省份[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractBirthYearOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>出生年月[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>出生年月[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`出生年月[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractEducationOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>学历[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>学历[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`学历[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractAddressOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>住址[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>住址[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`住址[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractLastLoginTimeOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>最近登陆时间[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>最近登陆时间[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`最近登陆时间[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractCertificationOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>认证情况[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>认证情况[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			// 清理HTML标签
			cleanText := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(match[1], "")
			return strings.TrimSpace(cleanText)
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`认证情况[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractRegisterTimeOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>注册时间[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>注册时间[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`注册时间[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractSelfDescriptionOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>自我描述[^<]*<br[^>]*>特长展示[：:]\s*</strong></td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>自我描述[^<]*特长展示[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`自我描述[^<]*特长展示[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractTeachingAreasOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>可授课区域[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>可授课区域[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`可授课区域[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractTeachingMethodsOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>可辅导方式[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>可辅导方式[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`可辅导方式[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractDetailedDescOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>详细描述[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>详细描述[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`详细描述[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractCertificatesOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>所获证书[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>所获证书[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`所获证书[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractTeachingResumeOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>家教简历[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>家教简历[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`家教简历[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractTeachingSubjectsOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>可教授科目[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>可教授科目[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			// 清理HTML标签
			cleanText := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(match[1], "")
			return strings.TrimSpace(cleanText)
		}
	}

	// 策略2: 关键字匹配
	if match := regexp.MustCompile(`可教授科目[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractTeachingExperienceOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>教学经验[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>教学经验[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	experiencePatterns := []string{
		`从事[^<]*教学工作(\d+)年`,
		`教学经验[^<]*(\d+)年`,
		`连续(\d+)年带毕业班`,
	}

	for _, pattern := range experiencePatterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return match[1] + "年"
		}
	}

	return ""
}

func extractTitleOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>职称[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>职称[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	titlePatterns := []string{
		`高级职称`,
		`中级职称`,
		`初级职称`,
		`特级教师`,
		`专业教师`,
	}

	for _, pattern := range titlePatterns {
		if strings.Contains(html, pattern) {
			return pattern
		}
	}

	return ""
}

func extractAchievementsOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>教学成果[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>教学成果[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	achievementPatterns := []string{
		`曾获[^<]*市级教学成绩奖`,
		`被评为[^<]*市级骨干教师`,
		`连续[^<]*年带毕业班`,
	}

	var achievements []string
	for _, pattern := range achievementPatterns {
		if match := regexp.MustCompile(pattern).FindString(html); match != "" {
			achievements = append(achievements, match)
		}
	}
	
	if len(achievements) > 0 {
		return strings.Join(achievements, "; ")
	}

	return ""
}

func extractAcademicPapersOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>学术论文[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>学术论文[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	paperPatterns := []string{
		`在[^<]*发表教学论文(\d+)余篇`,
		`发表教学论文(\d+)余篇`,
		`在《[^<]*》等[^<]*刊物上发表教学论文(\d+)余篇`,
	}

	for _, pattern := range paperPatterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return match[1] + "余篇"
		}
	}

	return ""
}

func extractTeachingMethodOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>教学方法[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>教学方法[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if strings.Contains(html, "摸索出一套行之有效的物理教学方法") {
		return "摸索出一套行之有效的物理教学方法"
	}

	if strings.Contains(html, "因人施教") {
		return "因人施教"
	}

	if strings.Contains(html, "灵活的家教教学方法") {
		return "灵活的家教教学方法"
	}

	return ""
}

func extractSuccessCasesOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>成功案例[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>成功案例[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if strings.Contains(html, "成功案例") {
		// 提取成功案例部分
		start := strings.Index(html, "成功案例")
		if start != -1 {
			end := start + 1000 // 取1000字符作为案例内容
			if end > len(html) {
				end = len(html)
			}
			content := html[start:end]
			// 清理HTML标签
			content = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(content, "")
			return strings.TrimSpace(content)
		}
	}

	return ""
}

func extractNetworkTeachingOptimized(html string) string {
	// 策略1: 从表格中提取（DOM解析）
	patterns := []string{
		`<td[^>]*>网络教学[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>网络教学[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 策略2: 关键字匹配
	if strings.Contains(html, "支持网络教学") {
		return "支持网络教学"
	}

	if strings.Contains(html, "网上辅导") {
		return "网上辅导"
	}

	return ""
}



// 测试函数
func TestOptimizedParser(t *testing.T) {
	// 这里可以添加测试用例
	fmt.Println("优化解析器测试完成")
}
