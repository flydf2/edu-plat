package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"

	_ "github.com/go-sql-driver/mysql"
)

// Teacher 教师信息结构
type Teacher struct {
	PlatformID string
	URL        string
	Name       string
	Gender     string
	University string
	Major      string
	Subjects   string
	Salary     string
	Location   string
	// 新增字段
	TeacherID          string // 教员编号
	Province           string // 来自省份
	BirthYear          string // 出生年月
	Education          string // 学历
	Address            string // 住址
	LastLoginTime      string // 最近登陆时间
	Certification      string // 认证情况
	RegisterTime       string // 注册时间
	SelfDescription    string // 自我描述/特长展示
	TeachingAreas      string // 可授课区域
	TeachingMethods    string // 可辅导方式
	DetailedDesc       string // 详细描述
	Certificates       string // 所获证书
	TeachingResume     string // 家教简历
	TeachingSubjects   string // 可教授科目
	TeachingExperience string // 教学经验
	Title              string // 职称
	Achievements       string // 教学成果
	AcademicPapers     string // 学术论文
	TeachingMethod     string // 教学方法
	SuccessCases       string // 成功案例
	NetworkTeaching    string // 网络教学支持
	CreatedAt          time.Time
}

// SpiderConfig 爬虫配置
type SpiderConfig struct {
	MaxPages             int    // 最大爬取页数
	DelayBetweenPages    int    // 页面间延迟(秒)
	DelayBetweenTeachers int    // 教师间延迟(秒)
	MaxRetries           int    // 最大重试次数
	UserAgent            string // 用户代理
}

// LoadConfig 加载配置
func LoadConfig() *SpiderConfig {
	return &SpiderConfig{
		MaxPages:             200, // 默认最大200页
		DelayBetweenPages:    5,   // 页面间延迟5秒
		DelayBetweenTeachers: 3,   // 教师间延迟3秒
		MaxRetries:           3,   // 最大重试3次
		UserAgent:            "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
	}
}

// PrintConfig 打印配置信息
func (c *SpiderConfig) PrintConfig() {
	fmt.Println("🔧 爬虫配置信息:")
	fmt.Printf("   📄 最大爬取页数: %d\n", c.MaxPages)
	fmt.Printf("   ⏱️  页面间延迟: %d 秒\n", c.DelayBetweenPages)
	fmt.Printf("   ⏱️  教师间延迟: %d 秒\n", c.DelayBetweenTeachers)
	fmt.Printf("   🔄 最大重试次数: %d\n", c.MaxRetries)
	fmt.Printf("   🌐 用户代理: %s\n", c.UserAgent)
	fmt.Println()
}

// truncateString 截断字符串
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// randomDelay 随机延迟，避免被识别为机器人
func randomDelay(baseDelay int) {
	// 在基础延迟基础上增加0-2秒的随机延迟
	extraDelay := rand.Intn(3)
	totalDelay := baseDelay + extraDelay
	fmt.Printf("   ⏱️  随机延迟 %d 秒\n", totalDelay)
	time.Sleep(time.Duration(totalDelay) * time.Second)
}

// convertGB2312ToUTF8 将GB2312编码转换为UTF8
func convertGB2312ToUTF8(gb2312Bytes []byte) (string, error) {
	reader := transform.NewReader(strings.NewReader(string(gb2312Bytes)), simplifiedchinese.GBK.NewDecoder())
	utf8Bytes, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	return string(utf8Bytes), nil
}

// 数据质量检查函数
func isDataQualitySufficient(teacher *Teacher) bool {
	// 定义重要字段（必须有的核心信息）
	criticalFields := []string{
		teacher.Name,
		teacher.TeacherID,
		teacher.University,
		teacher.Major,
		teacher.Subjects,
	}

	// 检查关键字段
	criticalCount := 0
	for _, field := range criticalFields {
		if strings.TrimSpace(field) != "" {
			criticalCount++
		}
	}

	// 关键字段至少要有3个
	if criticalCount < 3 {
		return false
	}

	// 定义所有字段
	allFields := []string{
		teacher.Name, teacher.Gender, teacher.University, teacher.Major, teacher.Subjects,
		teacher.Salary, teacher.Location, teacher.TeacherID, teacher.Province, teacher.BirthYear,
		teacher.Education, teacher.Address, teacher.LastLoginTime, teacher.Certification,
		teacher.RegisterTime, teacher.SelfDescription, teacher.TeachingAreas, teacher.TeachingMethods,
		teacher.DetailedDesc, teacher.Certificates, teacher.TeachingResume, teacher.TeachingSubjects,
		teacher.TeachingExperience, teacher.Title, teacher.Achievements, teacher.AcademicPapers,
		teacher.TeachingMethod, teacher.SuccessCases, teacher.NetworkTeaching,
	}

	// 统计有值的字段数量
	filledCount := 0
	for _, field := range allFields {
		if strings.TrimSpace(field) != "" {
			filledCount++
		}
	}

	// 至少60%的字段有值
	requiredFields := int(float64(len(allFields)) * 0.6)
	return filledCount >= requiredFields
}

// fetchPage 获取页面内容
func fetchPage(url string, userAgent string, maxRetries int) (string, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return "", err
		}

		// 设置请求头
		req.Header.Set("User-Agent", userAgent)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

		resp, err := client.Do(req)
		if err != nil {
			if attempt == maxRetries {
				return "", err
			}
			fmt.Printf("   ⚠️  第%d次请求失败，重试中...\n", attempt)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			if attempt == maxRetries {
				return "", fmt.Errorf("HTTP状态码: %d", resp.StatusCode)
			}
			fmt.Printf("   ⚠️  第%d次请求状态码异常(%d)，重试中...\n", attempt, resp.StatusCode)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}

		// 尝试转换编码
		html, err := convertGB2312ToUTF8(body)
		if err != nil {
			// 如果转换失败，直接使用原内容
			html = string(body)
		}

		return html, nil
	}

	return "", fmt.Errorf("所有重试都失败了")
}

// extractDetailURLs 从列表页提取详情页URL
func extractDetailURLs(html string) []string {
	var urls []string
	re := regexp.MustCompile(`href="([^"]*teacher_info-id-\d+\.htm[^"]*)"`)
	matches := re.FindAllStringSubmatch(html, -1)

	for _, match := range matches {
		if len(match) > 1 {
			link := match[1]
			if !strings.HasPrefix(link, "http") {
				link = "https://www.eduease.com" + link
			}
			urls = append(urls, link)
		}
	}

	return urls
}

// 基础解析函数
func extractName(html string) string {
	// 从标题提取
	if nameMatch := regexp.MustCompile(`<title[^>]*>([^<]+)</title>`).FindStringSubmatch(html); len(nameMatch) > 1 {
		title := nameMatch[1]
		if strings.Contains(title, "教员") {
			if teacherMatch := regexp.MustCompile(`([^_\-]+教员)`).FindStringSubmatch(title); len(teacherMatch) > 1 {
				return strings.TrimSpace(teacherMatch[1])
			}
			return strings.TrimSpace(title)
		}
	}

	// 从表格中提取
	patterns := []string{
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>([^<]*<span[^>]*>[^<]+</span>[^<]*)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			cleanText := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(match[1], "")
			return strings.TrimSpace(cleanText)
		}
	}

	// 关键字匹配
	if nameMatch := regexp.MustCompile(`姓名[：:]\s*([^<>\n]+)`).FindStringSubmatch(html); len(nameMatch) > 1 {
		return strings.TrimSpace(nameMatch[1])
	}

	return ""
}

func extractGender(html string) string {
	// 从姓名行中提取性别
	patterns := []string{
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>[^<]*<span[^>]*>([男女])</span></td>`,
		`<td[^>]*>姓名[：:]\s*</td>\s*<td[^>]*>[^<]*([男女])</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return match[1]
		}
	}

	// 关键字匹配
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

func extractUniversity(html string) string {
	// 从表格中提取
	patterns := []string{
		`<td[^>]*>高校[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`高校[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractMajor(html string) string {
	// 从表格中提取
	patterns := []string{
		`<td[^>]*>专业[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`专业[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractTeacherID(html string) string {
	// 从表格中提取
	patterns := []string{
		`<td[^>]*>教员编号[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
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

// 其他解析函数
func extractSubjects(html string) string {
	// 从表格中提取科目信息
	patterns := []string{
		`<td[^>]*>可教授科目[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>科目[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`可教授科目[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractSalary(html string) string {
	// 从表格中提取薪资信息
	patterns := []string{
		`<td[^>]*>薪资[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>时薪[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`薪资[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractLocation(html string) string {
	// 从表格中提取地点信息
	patterns := []string{
		`<td[^>]*>地点[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>地址[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`地点[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractProvince(html string) string {
	// 从表格中提取省份信息
	patterns := []string{
		`<td[^>]*>来自省份[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>省份[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`来自省份[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractBirthYear(html string) string {
	// 从表格中提取出生年月
	patterns := []string{
		`<td[^>]*>出生年月[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
		`<td[^>]*>出生[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`出生年月[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractEducation(html string) string {
	// 从表格中提取学历
	patterns := []string{
		`<td[^>]*>学历[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`学历[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractAddress(html string) string {
	// 从表格中提取住址
	patterns := []string{
		`<td[^>]*>住址[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`住址[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractLastLoginTime(html string) string {
	// 从表格中提取最近登陆时间
	patterns := []string{
		`<td[^>]*>最近登陆时间[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`最近登陆时间[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractCertification(html string) string {
	// 从表格中提取认证情况
	patterns := []string{
		`<td[^>]*>认证情况[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`认证情况[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractRegisterTime(html string) string {
	// 从表格中提取注册时间
	patterns := []string{
		`<td[^>]*>注册时间[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`注册时间[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractSelfDescription(html string) string {
	// 从表格中提取自我描述
	patterns := []string{
		`<td[^>]*>自我描述[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 500)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`自我描述[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 500)
	}

	return ""
}

func extractTeachingAreas(html string) string {
	// 从表格中提取可授课区域
	patterns := []string{
		`<td[^>]*>可授课区域[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`可授课区域[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractTeachingMethods(html string) string {
	// 从表格中提取可辅导方式
	patterns := []string{
		`<td[^>]*>可辅导方式[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`可辅导方式[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractDetailedDesc(html string) string {
	// 从表格中提取详细描述
	patterns := []string{
		`<td[^>]*>详细描述[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 1000)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`详细描述[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 1000)
	}

	return ""
}

func extractCertificates(html string) string {
	// 从表格中提取所获证书
	patterns := []string{
		`<td[^>]*>所获证书[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 500)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`所获证书[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 500)
	}

	return ""
}

func extractTeachingResume(html string) string {
	// 从表格中提取家教简历
	patterns := []string{
		`<td[^>]*>家教简历[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 1000)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`家教简历[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 1000)
	}

	return ""
}

func extractTeachingSubjects(html string) string {
	// 从表格中提取可教授科目
	patterns := []string{
		`<td[^>]*>可教授科目[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`可教授科目[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractTeachingExperience(html string) string {
	// 从表格中提取教学经验
	patterns := []string{
		`<td[^>]*>教学经验[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 500)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`教学经验[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 500)
	}

	return ""
}

func extractTitle(html string) string {
	// 从表格中提取职称
	patterns := []string{
		`<td[^>]*>职称[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`职称[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func extractAchievements(html string) string {
	// 从表格中提取教学成果
	patterns := []string{
		`<td[^>]*>教学成果[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 500)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`教学成果[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 500)
	}

	return ""
}

func extractAcademicPapers(html string) string {
	// 从表格中提取学术论文
	patterns := []string{
		`<td[^>]*>学术论文[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 500)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`学术论文[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 500)
	}

	return ""
}

func extractTeachingMethod(html string) string {
	// 从表格中提取教学方法
	patterns := []string{
		`<td[^>]*>教学方法[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 500)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`教学方法[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 500)
	}

	return ""
}

func extractSuccessCases(html string) string {
	// 从表格中提取成功案例
	patterns := []string{
		`<td[^>]*>成功案例[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return truncateString(strings.TrimSpace(match[1]), 1000)
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`成功案例[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return truncateString(strings.TrimSpace(match[1]), 1000)
	}

	return ""
}

func extractNetworkTeaching(html string) string {
	// 从表格中提取网络教学支持
	patterns := []string{
		`<td[^>]*>网络教学[：:]\s*</td>\s*<td[^>]*>([^<]+)</td>`,
	}

	for _, pattern := range patterns {
		if match := regexp.MustCompile(pattern).FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	// 关键字匹配
	if match := regexp.MustCompile(`网络教学[：:]\s*([^<>\n]+?)(?:</|$)`).FindStringSubmatch(html); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

// parseTeacherDetail 解析教师详情页面
func parseTeacherDetail(html, url string) *Teacher {
	teacher := &Teacher{
		URL:       url,
		CreatedAt: time.Now(),
	}

	// 从URL提取平台ID
	re := regexp.MustCompile(`teacher_info-id-(\d+)\.htm`)
	if matches := re.FindStringSubmatch(url); len(matches) > 1 {
		teacher.PlatformID = matches[1]
	} else {
		// 尝试其他ID提取模式
		if idMatch := regexp.MustCompile(`id=(\d+)`).FindStringSubmatch(url); len(idMatch) > 1 {
			teacher.PlatformID = idMatch[1]
		} else if idMatch := regexp.MustCompile(`/(\d+)(?:\.htm|\.php)?$`).FindStringSubmatch(url); len(idMatch) > 1 {
			teacher.PlatformID = idMatch[1]
		}
	}

	// 使用现有的解析函数
	teacher.Name = extractName(html)
	teacher.Gender = extractGender(html)
	teacher.University = extractUniversity(html)
	teacher.Major = extractMajor(html)
	teacher.TeacherID = extractTeacherID(html)

	// 使用其他解析函数
	teacher.Subjects = extractSubjects(html)
	teacher.Salary = extractSalary(html)
	teacher.Location = extractLocation(html)
	teacher.Province = extractProvince(html)
	teacher.BirthYear = extractBirthYear(html)
	teacher.Education = extractEducation(html)
	teacher.Address = extractAddress(html)
	teacher.LastLoginTime = extractLastLoginTime(html)
	teacher.Certification = extractCertification(html)
	teacher.RegisterTime = extractRegisterTime(html)
	teacher.SelfDescription = extractSelfDescription(html)
	teacher.TeachingAreas = extractTeachingAreas(html)
	teacher.TeachingMethods = extractTeachingMethods(html)
	teacher.DetailedDesc = extractDetailedDesc(html)
	teacher.Certificates = extractCertificates(html)
	teacher.TeachingResume = extractTeachingResume(html)
	teacher.TeachingSubjects = extractTeachingSubjects(html)
	teacher.TeachingExperience = extractTeachingExperience(html)
	teacher.Title = extractTitle(html)
	teacher.Achievements = extractAchievements(html)
	teacher.AcademicPapers = extractAcademicPapers(html)
	teacher.TeachingMethod = extractTeachingMethod(html)
	teacher.SuccessCases = extractSuccessCases(html)
	teacher.NetworkTeaching = extractNetworkTeaching(html)

	// 数据质量检查：只有当至少60%的字段有值时才返回教师信息
	if !isDataQualitySufficient(teacher) {
		return nil
	}

	return teacher
}

// 数据库操作函数
func connectDatabase() (*sql.DB, error) {
	dsn := "root:12345678@tcp(localhost:3306)/spider_service?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// 测试连接
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}

func updateTableStructure(db *sql.DB) error {
	// 检查并添加缺失的列
	columns := map[string]string{
		"teacher_id":          "VARCHAR(100)",
		"province":            "VARCHAR(100)",
		"birth_year":          "VARCHAR(100)",
		"education":           "VARCHAR(100)",
		"address":             "VARCHAR(500)",
		"last_login_time":     "VARCHAR(100)",
		"certification":       "VARCHAR(100)",
		"register_time":       "VARCHAR(100)",
		"self_description":    "TEXT",
		"teaching_areas":      "VARCHAR(500)",
		"teaching_methods":    "VARCHAR(500)",
		"detailed_desc":       "TEXT",
		"certificates":        "TEXT",
		"teaching_resume":     "TEXT",
		"teaching_subjects":   "VARCHAR(500)",
		"teaching_experience": "TEXT",
		"title":               "VARCHAR(100)",
		"achievements":        "TEXT",
		"academic_papers":     "TEXT",
		"teaching_method":     "TEXT",
		"success_cases":       "TEXT",
		"network_teaching":    "VARCHAR(100)",
	}

	for columnName, columnType := range columns {
		// 检查列是否存在
		var exists int
		query := "SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = 'spider_service' AND TABLE_NAME = 'teachers' AND COLUMN_NAME = ?"
		err := db.QueryRow(query, columnName).Scan(&exists)
		if err != nil {
			return err
		}

		if exists == 0 {
			// 列不存在，添加它
			alterQuery := fmt.Sprintf("ALTER TABLE teachers ADD COLUMN %s %s", columnName, columnType)
			_, err = db.Exec(alterQuery)
			if err != nil {
				return fmt.Errorf("添加列 %s 失败: %v", columnName, err)
			}
			fmt.Printf("   ✅ 添加列: %s\n", columnName)
		}
	}

	return nil
}

func saveTeacher(db *sql.DB, teacher *Teacher) error {
	// 检查是否已存在
	var exists int
	err := db.QueryRow("SELECT COUNT(*) FROM teachers WHERE platform_id = ?", teacher.PlatformID).Scan(&exists)
	if err != nil {
		return err
	}

	if exists > 0 {
		// 更新现有记录
		query := `UPDATE teachers SET 
			name = ?, gender = ?, university = ?, major = ?, subjects = ?, salary = ?, location = ?,
			teacher_id = ?, province = ?, birth_year = ?, education = ?, address = ?, last_login_time = ?,
			certification = ?, register_time = ?, self_description = ?, teaching_areas = ?, teaching_methods = ?,
			detailed_desc = ?, certificates = ?, teaching_resume = ?, teaching_subjects = ?, teaching_experience = ?,
			title = ?, achievements = ?, academic_papers = ?, teaching_method = ?, success_cases = ?, network_teaching = ?,
			updated_at = NOW()
			WHERE platform_id = ?`

		_, err = db.Exec(query,
			teacher.Name, teacher.Gender, teacher.University, teacher.Major, teacher.Subjects, teacher.Salary, teacher.Location,
			teacher.TeacherID, teacher.Province, teacher.BirthYear, teacher.Education, teacher.Address, teacher.LastLoginTime,
			teacher.Certification, teacher.RegisterTime, teacher.SelfDescription, teacher.TeachingAreas, teacher.TeachingMethods,
			teacher.DetailedDesc, teacher.Certificates, teacher.TeachingResume, teacher.TeachingSubjects, teacher.TeachingExperience,
			teacher.Title, teacher.Achievements, teacher.AcademicPapers, teacher.TeachingMethod, teacher.SuccessCases, teacher.NetworkTeaching,
			teacher.PlatformID)
	} else {
		// 插入新记录
		query := `INSERT INTO teachers (
			platform_id, url, name, gender, university, major, subjects, salary, location,
			teacher_id, province, birth_year, education, address, last_login_time,
			certification, register_time, self_description, teaching_areas, teaching_methods,
			detailed_desc, certificates, teaching_resume, teaching_subjects, teaching_experience,
			title, achievements, academic_papers, teaching_method, success_cases, network_teaching,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`

		_, err = db.Exec(query,
			teacher.PlatformID, teacher.URL, teacher.Name, teacher.Gender, teacher.University, teacher.Major, teacher.Subjects, teacher.Salary, teacher.Location,
			teacher.TeacherID, teacher.Province, teacher.BirthYear, teacher.Education, teacher.Address, teacher.LastLoginTime,
			teacher.Certification, teacher.RegisterTime, teacher.SelfDescription, teacher.TeachingAreas, teacher.TeachingMethods,
			teacher.DetailedDesc, teacher.Certificates, teacher.TeachingResume, teacher.TeachingSubjects, teacher.TeachingExperience,
			teacher.Title, teacher.Achievements, teacher.AcademicPapers, teacher.TeachingMethod, teacher.SuccessCases, teacher.NetworkTeaching)
	}

	return err
}

func getDatabaseStats(db *sql.DB) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM teachers").Scan(&count)
	return count, err
}

// 主程序
func main() {
	fmt.Println("🚀 易教网基础爬虫服务启动中...")
	fmt.Println("==================================")

	// 1. 加载配置
	config := LoadConfig()
	config.PrintConfig()

	// 2. 连接数据库
	fmt.Println("2. 连接数据库...")
	db, err := connectDatabase()
	if err != nil {
		log.Fatalf("❌ 数据库连接失败: %v", err)
	}
	defer db.Close()
	fmt.Println("   ✅ 数据库连接成功")

	// 更新表结构
	fmt.Println("3. 更新表结构...")
	err = updateTableStructure(db)
	if err != nil {
		log.Fatalf("❌ 更新表结构失败: %v", err)
	}
	fmt.Println("   ✅ 表结构更新完成")

	// 获取初始数据统计
	initialCount, err := getDatabaseStats(db)
	if err != nil {
		log.Printf("⚠️  获取初始统计失败: %v", err)
		initialCount = 0
	}
	fmt.Printf("   📊 数据库中共有 %d 条教师记录\n", initialCount)

	// 3. 开始爬取
	fmt.Println("4. 开始爬取教师信息...")
	totalTeachers := 0

	// 设置随机种子
	rand.Seed(time.Now().UnixNano())

	// 爬取指定页数
	for page := 1; page <= config.MaxPages; page++ {
		fmt.Printf("\n📄 正在爬取第 %d 页...\n", page)

		// 构建列表页URL
		listURL := fmt.Sprintf("https://www.eduease.com/teacher_list.php?page=%d", page)

		// 获取列表页
		html, err := fetchPage(listURL, config.UserAgent, config.MaxRetries)
		if err != nil {
			fmt.Printf("   ❌ 获取第%d页失败: %v\n", page, err)
			continue
		}

		// 提取详情页URL
		detailURLs := extractDetailURLs(html)
		if len(detailURLs) == 0 {
			fmt.Printf("   ⚠️  第%d页没有找到教师详情链接\n", page)
			break
		}

		fmt.Printf("   🔍 找到 %d 个教师详情链接\n", len(detailURLs))

		pageTeachers := 0
		for i, detailURL := range detailURLs {
			fmt.Printf("   👤 [%d/%d] 正在解析: %s\n", i+1, len(detailURLs), detailURL)

			// 获取详情页
			detailHTML, err := fetchPage(detailURL, config.UserAgent, config.MaxRetries)
			if err != nil {
				fmt.Printf("      ❌ 获取详情页失败: %v\n", err)
				continue
			}

			// 解析教师信息
			teacher := parseTeacherDetail(detailHTML, detailURL)
			if teacher == nil {
				fmt.Printf("      ⚠️  数据质量不足，跳过此教师\n")
				continue
			}

			// 打印解析结果
			fmt.Printf("      📝 解析结果: ")
			if teacher.Name != "" {
				fmt.Printf("姓名=%s ", teacher.Name)
			}
			if teacher.Gender != "" {
				fmt.Printf("性别=%s ", teacher.Gender)
			}
			if teacher.University != "" {
				fmt.Printf("院校=%s ", teacher.University)
			}
			if teacher.Major != "" {
				fmt.Printf("专业=%s ", teacher.Major)
			}
			if teacher.Subjects != "" {
				fmt.Printf("科目=%s ", teacher.Subjects)
			}
			if teacher.Salary != "" {
				fmt.Printf("薪资=%s ", teacher.Salary)
			}
			if teacher.Location != "" {
				fmt.Printf("地点=%s ", teacher.Location)
			}
			if teacher.TeacherID != "" {
				fmt.Printf("编号=%s ", teacher.TeacherID)
			}
			if teacher.Province != "" {
				fmt.Printf("省份=%s ", teacher.Province)
			}
			if teacher.Education != "" {
				fmt.Printf("学历=%s ", teacher.Education)
			}
			if teacher.TeachingAreas != "" {
				fmt.Printf("授课区域=%s ", teacher.TeachingAreas)
			}
			if teacher.TeachingMethods != "" {
				fmt.Printf("辅导方式=%s ", teacher.TeachingMethods)
			}
			if teacher.Title != "" {
				fmt.Printf("职称=%s ", teacher.Title)
			}
			if teacher.TeachingExperience != "" {
				fmt.Printf("教学经验=%s ", teacher.TeachingExperience)
			}
			if teacher.NetworkTeaching != "" {
				fmt.Printf("网络教学=%s ", teacher.NetworkTeaching)
			}

			fmt.Println()

			// 保存到数据库
			err = saveTeacher(db, teacher)
			if err != nil {
				fmt.Printf("      ❌ 保存失败: %v\n", err)
			} else {
				fmt.Printf("      ✅ 教师信息保存成功\n")
				pageTeachers++
				totalTeachers++
			}

			// 教师间随机延迟
			if i < len(detailURLs)-1 {
				randomDelay(config.DelayBetweenTeachers)
			}
		}

		fmt.Printf("   ✅ 第%d页完成，新增 %d 个教师\n", page, pageTeachers)

		// 页面间随机延迟
		if page < config.MaxPages {
			randomDelay(config.DelayBetweenPages)
		}
	}

	// 4. 查询数据统计
	fmt.Println("5. 查询数据统计...")
	finalCount, err := getDatabaseStats(db)
	if err != nil {
		log.Printf("⚠️  获取最终统计失败: %v", err)
	} else {
		newRecords := finalCount - initialCount
		fmt.Printf("   📊 数据库中共有 %d 条教师记录\n", finalCount)
		fmt.Printf("   🆕 本次爬取新增 %d 条记录\n", newRecords)
	}

	fmt.Println()
	fmt.Println("🎉 易教网基础爬虫服务运行完成！")
	fmt.Println("📚 数据已保存到 spider_service.teachers 表")
	fmt.Println("🔍 可以使用以下命令查看数据:")
	fmt.Println("   mysql -u root -p12345678 spider_service -e 'SELECT COUNT(*) FROM teachers;'")
	fmt.Println("   mysql -u root -p12345678 spider_service -e 'SELECT * FROM teachers ORDER BY created_at DESC LIMIT 10;'")
}
